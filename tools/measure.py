#!/usr/bin/env python3
"""What an app costs on Linux: time from start to its first picture, memory and size.

usage: tools/measure.py build/desktop/NAME-linux/NAME ...

Give the old and the new version in one call: numbers from different computers can't be compared.
It draws in a hidden screen of its own (Xvfb) and looks at the pixels. The window itself can appear
long before or only with the picture, so its appearance says little.
"""
import mmap, os, shutil, statistics, subprocess, sys, tempfile, time

W, H, ROUNDS, SCREEN = 1000, 700, 7, ":87"


def main(apps):
    folder = tempfile.mkdtemp()
    screen = subprocess.Popen(["Xvfb", SCREEN, "-screen", "0", f"{W}x{H}x24", "-fbdir", folder], stderr=subprocess.DEVNULL)
    try:
        time.sleep(1)
        with open(f"{folder}/Xvfb_screen0", "rb") as f:
            pixels = mmap.mmap(f.fileno(), 0, prot=mmap.PROT_READ)
        for app in apps:
            measure(app, pixels)
    finally:
        screen.terminate()
        screen.wait()
        shutil.rmtree(folder)


def colours(pixels):
    start = len(pixels) - W * H * 4
    return len({pixels[start + i * 4 : start + i * 4 + 4] for i in range(150 * W, 340 * W, 37)})


def measure(app, pixels):
    env = dict(os.environ, DISPLAY=SCREEN)
    env.pop("WAYLAND_DISPLAY", None)
    times, memory = [], (0, 0)
    for _ in range(ROUNDS):
        env["FASTBLOOD_DATA"] = tempfile.mkdtemp()
        end = time.time() + 2
        while colours(pixels) > 1 and time.time() < end:
            time.sleep(0.02)
        start = time.perf_counter()
        run = subprocess.Popen([os.path.abspath(app)], env=env)
        while colours(pixels) < 4:
            if time.perf_counter() - start > 10 or run.poll() is not None:
                run.kill()
                sys.exit(f"{app}: no picture")
            time.sleep(0.001)
        times.append((time.perf_counter() - start) * 1000)
        time.sleep(0.3)
        memory = resident(run.pid)
        run.kill()
        run.wait()
        shutil.rmtree(env["FASTBLOOD_DATA"])
    here = os.path.dirname(os.path.abspath(app))
    packed = subprocess.run(["tar", "cz", "-C", here, "."], capture_output=True, check=True).stdout
    print(os.path.basename(app))
    print(f"  first picture  {statistics.median(times):.0f} ms (median of {ROUNDS}, {min(times):.0f} to {max(times):.0f})")
    print(f"  memory         {memory[0]} MB, of which {memory[1]} MB is not shared with other programs")
    print(f"  size           {os.path.getsize(here + '/lib/program') // 1024} KB program, {len(packed) // 1024} KB for the folder as .tar.gz")


def resident(pid):
    kb = {}
    for line in open(f"/proc/{pid}/smaps_rollup"):
        words = line.split()
        if words[-1] == "kB":
            kb[words[0]] = int(words[1])
    return kb["Rss:"] // 1024, (kb["Private_Clean:"] + kb["Private_Dirty:"]) // 1024


if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    main(sys.argv[1:])
