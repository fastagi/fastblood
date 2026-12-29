// Calls to servers, through the system's own libcurl. One thread runs all of them, and it sleeps while
// nothing happens. When a call ends it writes one byte to a pipe, and the window's loop watches that.
//
// libcurl is opened when the first call is made, so an app that never calls a server doesn't need it.
// Its numbers below come from curl.h. libcurl never changes them: https://curl.se/libcurl/abi.html
#include <dlfcn.h>
#include <fcntl.h>
#include <pthread.h>
#include <signal.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

enum { OPT_WRITEDATA = 10001, OPT_URL = 10002, OPT_POSTFIELDS = 10015, OPT_USERAGENT = 10018, OPT_HTTPHEADER = 10023,
       OPT_CUSTOMREQUEST = 10036, OPT_NOBODY = 44, OPT_NOSIGNAL = 99, OPT_ACCEPT_ENCODING = 10102, OPT_PRIVATE = 10103,
       OPT_POSTFIELDSIZE_LARGE = 30120, OPT_TIMEOUT_MS = 155, OPT_CONNECTTIMEOUT_MS = 156, OPT_NOPROXY = 10177,
       OPT_PROTOCOLS = 181, OPT_WRITEFUNCTION = 20011, OPT_QUICK_EXIT = 322 };
enum { INFO_RESPONSE_CODE = 0x200002, INFO_PRIVATE = 0x100015, MSG_DONE = 1, GLOBAL_DEFAULT = 3 };
enum { NO_ERROR = 0, OFFLINE = 1, TIMED_OUT = 2, UNTRUSTED = 3, FAILED = 4 };
#define MAX_BODY (32u << 20)

typedef struct { int msg; void *easy; union { void *any; int result; } data; } Done;

static struct {
    int (*global_init)(long);
    void *(*easy_init)(void);
    int (*easy_setopt)(void *, int, ...);
    int (*easy_getinfo)(void *, int, ...);
    void (*easy_cleanup)(void *);
    void *(*slist_append)(void *, const char *);
    void (*slist_free_all)(void *);
    void *(*multi_init)(void);
    int (*multi_add_handle)(void *, void *);
    int (*multi_remove_handle)(void *, void *);
    int (*multi_perform)(void *, int *);
    int (*multi_poll)(void *, void *, unsigned, int, int *);
    int (*multi_wakeup)(void *);
    Done *(*multi_info_read)(void *, int *);
    int (*multi_cleanup)(void *);
} curl;

typedef struct Job {
    struct Job *next;
    uint64_t ticket;
    void *easy, *headers;
    char *sent, *body;
    size_t len, cap;
    long status;
    int error;
} Job;

static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_t thread;
static void *multi;
static Job *waiting, *running, *finished;  // `running` belongs to the thread
static int pipe_in = -1, pipe_out = -1;
static bool stopping;
static uint64_t last_ticket;

static bool load(void) {
    static const char *names[] = { "libcurl.so.4", "libcurl-gnutls.so.4", "/usr/lib/libcurl.4.dylib", "libcurl.4.dylib" };
    void *lib = NULL;
    for (size_t i = 0; !lib && i < sizeof names / sizeof *names; i++) lib = dlopen(names[i], RTLD_NOW | RTLD_LOCAL);
    if (!lib) return false;
#define GET(field) if (!(*(void **)&curl.field = dlsym(lib, "curl_" #field))) return false
    GET(global_init); GET(easy_init); GET(easy_setopt); GET(easy_getinfo); GET(easy_cleanup);
    GET(slist_append); GET(slist_free_all); GET(multi_init); GET(multi_add_handle); GET(multi_remove_handle);
    GET(multi_perform); GET(multi_poll); GET(multi_wakeup); GET(multi_info_read); GET(multi_cleanup);
#undef GET
    return curl.global_init(GLOBAL_DEFAULT) == 0;
}

static void drop(Job *j) {
    if (j->easy) curl.easy_cleanup(j->easy);
    if (j->headers) curl.slist_free_all(j->headers);
    free(j->sent);
    free(j->body);
    free(j);
}

static size_t received(char *data, size_t size, size_t n, void *to) {
    Job *j = to;
    size_t more = size * n;
    if (more > MAX_BODY - j->len) return 0;
    if (j->len + more > j->cap) {
        size_t cap = j->cap ? j->cap : 4096;
        while (cap < j->len + more) cap *= 2;
        char *grown = realloc(j->body, cap);
        if (!grown) return 0;
        j->body = grown;
        j->cap = cap;
    }
    memcpy(j->body + j->len, data, more);
    j->len += more;
    return more;
}

static int kind_of(int result) {
    switch (result) {
        case 0: return NO_ERROR;
        case 5: case 6: case 7: case 52: case 55: case 56: return OFFLINE;  // name, connection, or cut off
        case 28: return TIMED_OUT;
        case 51: case 60: case 77: case 83: case 90: case 91: return UNTRUSTED;
        default: return FAILED;
    }
}

static void *work(void *arg) {
    (void)arg;
    for (;;) {
        pthread_mutex_lock(&lock);
        bool stop = stopping;
        Job *fresh = waiting;
        waiting = NULL;
        pthread_mutex_unlock(&lock);
        while (fresh) {
            Job *j = fresh;
            fresh = j->next;
            j->next = running;
            running = j;
            curl.multi_add_handle(multi, j->easy);
        }
        if (stop) break;
        int busy = 0, left = 0;
        curl.multi_perform(multi, &busy);
        for (Done *d; (d = curl.multi_info_read(multi, &left));) {
            if (d->msg != MSG_DONE) continue;
            int result = d->data.result;
            void *easy = d->easy;
            Job *j = NULL;
            curl.easy_getinfo(easy, INFO_PRIVATE, &j);
            curl.easy_getinfo(easy, INFO_RESPONSE_CODE, &j->status);
            curl.multi_remove_handle(multi, easy);
            j->error = kind_of(result);
            for (Job **p = &running; *p; p = &(*p)->next) if (*p == j) { *p = j->next; break; }
            j->next = NULL;
            pthread_mutex_lock(&lock);
            Job **end = &finished;
            while (*end) end = &(*end)->next;
            *end = j;
            pthread_mutex_unlock(&lock);
            // A full pipe already holds a byte that wakes the window.
            if (write(pipe_in, "x", 1) < 0) {}
        }
        curl.multi_poll(multi, NULL, 0, 60000, NULL);
    }
    while (running) {
        Job *j = running;
        running = j->next;
        curl.multi_remove_handle(multi, j->easy);
        drop(j);
    }
    return NULL;
}

// Answers the end of the pipe to watch, or -1 if this computer has no usable libcurl.
int32_t fast_net_open(void) {
    if (pipe_out >= 0) return pipe_out;
    int ends[2];
    if (!load() || !(multi = curl.multi_init()) || pipe(ends)) return -1;
    for (int i = 0; i < 2; i++) { fcntl(ends[i], F_SETFL, O_NONBLOCK); fcntl(ends[i], F_SETFD, FD_CLOEXEC); }
    pipe_in = ends[1];
    // The window's thread handles signals, not this one.
    sigset_t all, before;
    sigfillset(&all);
    pthread_sigmask(SIG_SETMASK, &all, &before);
    int bad = pthread_create(&thread, NULL, work, NULL);
    pthread_sigmask(SIG_SETMASK, &before, NULL);
    if (bad) { close(ends[0]); close(ends[1]); return -1; }
    return pipe_out = ends[0];
}

static char *text(const uint8_t *s, size_t n) {
    char *t = malloc(n + 1);
    if (t) { if (n) memcpy(t, s, n); t[n] = 0; }
    return t;
}

// `headers` has one per line. Answers the call's number, or 0 if it can't be made.
uint64_t fast_net_start(const uint8_t *method, size_t method_n, const uint8_t *url, size_t url_n, const uint8_t *headers, size_t headers_n,
                        const uint8_t *body, size_t body_n, uint32_t timeout_ms, bool local) {
    char *m = text(method, method_n), *u = text(url, url_n), *h = text(headers, headers_n);
    Job *j = calloc(1, sizeof *j);
    bool ok = m && u && h && j && (j->sent = text(body, body_n)) && (j->easy = curl.easy_init());
    if (ok) {
        char *rest = h, *line;
        while (ok && (line = strsep(&rest, "\n"))) {
            if (!*line) continue;
            void *more = curl.slist_append(j->headers, line);
            if (more) j->headers = more; else ok = false;
        }
        void *e = j->easy;
        ok = ok && !curl.easy_setopt(e, OPT_URL, u) && !curl.easy_setopt(e, OPT_CUSTOMREQUEST, m)
            && !curl.easy_setopt(e, OPT_PROTOCOLS, local ? 3L : 2L)  // HTTP and HTTPS, or HTTPS only
            && !curl.easy_setopt(e, OPT_WRITEFUNCTION, received) && !curl.easy_setopt(e, OPT_WRITEDATA, j)
            && !curl.easy_setopt(e, OPT_PRIVATE, j) && !curl.easy_setopt(e, OPT_NOSIGNAL, 1L)
            && !curl.easy_setopt(e, OPT_TIMEOUT_MS, (long)timeout_ms) && !curl.easy_setopt(e, OPT_CONNECTTIMEOUT_MS, 10000L)
            && !curl.easy_setopt(e, OPT_HTTPHEADER, j->headers);
        if (ok && body_n) {
            ok = !curl.easy_setopt(e, OPT_POSTFIELDSIZE_LARGE, (int64_t)body_n) && !curl.easy_setopt(e, OPT_POSTFIELDS, j->sent);
        }
        if (ok && !strcmp(m, "HEAD")) ok = !curl.easy_setopt(e, OPT_NOBODY, 1L);
        if (ok && local) ok = !curl.easy_setopt(e, OPT_NOPROXY, "*");
        // Older versions don't know these two. The call works without them.
        curl.easy_setopt(e, OPT_ACCEPT_ENCODING, "");
        curl.easy_setopt(e, OPT_QUICK_EXIT, 1L);
    }
    free(m); free(u); free(h);
    if (!ok) { if (j) drop(j); return 0; }
    pthread_mutex_lock(&lock);
    uint64_t ticket = j->ticket = ++last_ticket;
    Job **end = &waiting;
    while (*end) end = &(*end)->next;
    *end = j;
    pthread_mutex_unlock(&lock);
    curl.multi_wakeup(multi);
    return ticket;
}

// Looks at the oldest finished call. Answers its number, or 0 if there is none.
uint64_t fast_net_next(uint32_t *status, uint32_t *error, uint64_t *len) {
    char bin[64];
    while (read(pipe_out, bin, sizeof bin) > 0) {}
    pthread_mutex_lock(&lock);
    Job *j = finished;
    pthread_mutex_unlock(&lock);
    if (!j) return 0;
    *status = (uint32_t)j->status;
    *error = (uint32_t)j->error;
    *len = j->len;
    return j->ticket;
}

// Copies the body of the call `fast_net_next` showed, and forgets the call.
void fast_net_take(uint8_t *out, size_t n) {
    pthread_mutex_lock(&lock);
    Job *j = finished;
    if (j) finished = j->next;
    pthread_mutex_unlock(&lock);
    if (!j) return;
    if (n > j->len) n = j->len;
    if (n) memcpy(out, j->body, n);
    drop(j);
}

// Stops the calls that still run.
void fast_net_close(void) {
    if (pipe_out < 0) return;
    pthread_mutex_lock(&lock);
    stopping = true;
    pthread_mutex_unlock(&lock);
    curl.multi_wakeup(multi);
    pthread_join(thread, NULL);
    while (finished) { Job *j = finished; finished = j->next; drop(j); }
    curl.multi_cleanup(multi);
    close(pipe_in);
    close(pipe_out);
    pipe_in = pipe_out = -1;
}
