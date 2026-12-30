// Secrets in the system's safe storage: the Secret Service on Linux (GNOME Keyring, KWallet, KeePassXC),
// through the system's libsecret. One thread does the work in order, because the system may ask the
// person to unlock the storage, and a wait like that must not stop the window.
//
// libsecret is opened when it is first needed. The declarations below are from its secret-schema.h and
// secret-password.h.
#include <dlfcn.h>
#include <fcntl.h>
#include <pthread.h>
#include <signal.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

enum { KEEP = 0, RECALL = 1, FORGET = 2 };
enum { DONE = 0, FOUND = 1, MISSING = 2, FAILED = 3 };

typedef struct {
    const char *name;
    int flags;
    struct { const char *name; int type; } attributes[32];
    int reserved;
    void *more[7];
} Schema;
typedef struct { uint32_t domain; int code; char *message; } Error;

typedef struct Job {
    struct Job *next;
    uint32_t kind, result;
    char *name, *secret;
} Job;

static int (*store)(const Schema *, const char *, const char *, const char *, void *, Error **, ...);
static char *(*lookup)(const Schema *, void *, Error **, ...);
static int (*clear)(const Schema *, void *, Error **, ...);
static void (*free_secret)(char *);
static void (*free_error)(Error *);

static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t changed = PTHREAD_COND_INITIALIZER;
static Job *waiting, *finished;
static bool busy;
static int pipe_in = -1, pipe_out = -1;
static char *app_id, *app_title;
static Schema schema;

static char *text(const uint8_t *s, size_t n) {
    char *t = malloc(n + 1);
    if (t) { if (n) memcpy(t, s, n); t[n] = 0; }
    return t;
}

// The compiler may drop a memset before free, but not this.
static void wipe(char *s) {
    if (s) for (volatile char *p = s; *p; p++) *p = 0;
    free(s);
}

static void drop(Job *j) { wipe(j->secret); free(j->name); free(j); }

static void add(Job **list, Job *j) {
    while (*list) list = &(*list)->next;
    j->next = NULL;
    *list = j;
}

static void run(Job *j) {
    Error *e = NULL;
    if (j->kind == KEEP) {
        char label[256];
        snprintf(label, sizeof label, "%s (%s)", app_title, j->name);
        store(&schema, "default", label, j->secret, NULL, &e, "app", app_id, "name", j->name, NULL);
        wipe(j->secret);
        j->secret = NULL;
        j->result = DONE;
    } else if (j->kind == RECALL) {
        char *found = lookup(&schema, NULL, &e, "app", app_id, "name", j->name, NULL);
        j->result = found ? FOUND : MISSING;
        if (found) { wipe(j->secret); j->secret = strdup(found); free_secret(found); }
    } else {
        clear(&schema, NULL, &e, "app", app_id, "name", j->name, NULL);
        j->result = DONE;
    }
    if (e) {
        fprintf(stderr, "The system's safe storage: %s\n", e->message);
        free_error(e);
        j->result = FAILED;
    }
}

static void *work(void *arg) {
    (void)arg;
    pthread_mutex_lock(&lock);
    for (;;) {
        while (!waiting) pthread_cond_wait(&changed, &lock);
        Job *j = waiting;
        waiting = j->next;
        busy = true;
        pthread_mutex_unlock(&lock);
        run(j);
        pthread_mutex_lock(&lock);
        busy = false;
        if (j->result == DONE) drop(j);
        else { add(&finished, j); if (write(pipe_in, "x", 1) < 0) {} }
        pthread_cond_broadcast(&changed);
    }
}

static bool load(void) {
    void *lib = dlopen("libsecret-1.so.0", RTLD_NOW | RTLD_LOCAL);
    return lib && (*(void **)&store = dlsym(lib, "secret_password_store_sync")) && (*(void **)&lookup = dlsym(lib, "secret_password_lookup_sync"))
        && (*(void **)&clear = dlsym(lib, "secret_password_clear_sync")) && (*(void **)&free_secret = dlsym(lib, "secret_password_free"))
        && (*(void **)&free_error = dlsym(lib, "g_error_free"));
}

// Answers the end of the pipe to watch, or -1 if this system has no storage we can use.
int32_t fast_safe_open(const uint8_t *id, size_t id_n, const uint8_t *title, size_t title_n) {
    if (pipe_out >= 0) return pipe_out;
    if (!load() || !(app_id = text(id, id_n)) || !(app_title = text(title, title_n))) return -1;
    schema = (Schema){ .name = app_id, .attributes = { { "app", 0 }, { "name", 0 } } };
    int ends[2];
    if (pipe(ends)) return -1;
    for (int i = 0; i < 2; i++) { fcntl(ends[i], F_SETFL, O_NONBLOCK); fcntl(ends[i], F_SETFD, FD_CLOEXEC); }
    pipe_in = ends[1];
    sigset_t all, before;
    sigfillset(&all);
    pthread_sigmask(SIG_SETMASK, &all, &before);
    pthread_t thread;
    int bad = pthread_create(&thread, NULL, work, NULL);
    pthread_sigmask(SIG_SETMASK, &before, NULL);
    if (bad) { close(ends[0]); close(ends[1]); return -1; }
    pthread_detach(thread);
    return pipe_out = ends[0];
}

bool fast_safe_start(uint32_t kind, const uint8_t *name, size_t name_n, const uint8_t *secret, size_t secret_n) {
    Job *j = calloc(1, sizeof *j);
    if (!j) return false;
    j->kind = kind;
    if (!(j->name = text(name, name_n)) || !(j->secret = text(secret, secret_n))) { drop(j); return false; }
    pthread_mutex_lock(&lock);
    add(&waiting, j);
    pthread_cond_broadcast(&changed);
    pthread_mutex_unlock(&lock);
    return true;
}

// Looks at the oldest answer. False if there is none.
bool fast_safe_next(uint32_t *result, uint64_t *name_len, uint64_t *len) {
    char bin[64];
    while (read(pipe_out, bin, sizeof bin) > 0) {}
    pthread_mutex_lock(&lock);
    Job *j = finished;
    pthread_mutex_unlock(&lock);
    if (!j) return false;
    *result = j->result;
    *name_len = strlen(j->name);
    *len = j->secret ? strlen(j->secret) : 0;
    return true;
}

// Copies the answer `fast_safe_next` showed, and forgets it.
void fast_safe_take(uint8_t *name, size_t name_n, uint8_t *secret, size_t secret_n) {
    pthread_mutex_lock(&lock);
    Job *j = finished;
    if (j) finished = j->next;
    pthread_mutex_unlock(&lock);
    if (!j) return;
    if (name_n) memcpy(name, j->name, name_n);
    if (secret_n) memcpy(secret, j->secret, secret_n);
    drop(j);
}

// Lets what was asked for finish, so a token that was just renewed is not lost. If the system is
// waiting for the person, the app closes after two seconds anyway.
void fast_safe_close(void) {
    if (pipe_out < 0) return;
    struct timespec until;
    clock_gettime(CLOCK_REALTIME, &until);
    until.tv_sec += 2;
    pthread_mutex_lock(&lock);
    while ((waiting || busy) && !pthread_cond_timedwait(&changed, &lock, &until)) {}
    pthread_mutex_unlock(&lock);
}
