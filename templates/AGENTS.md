# App

Written in Blood (https://github.com/anomalyco/blood) on FastBlood. One codebase for desktop, phones and web.

| To | Run |
|---|---|
| Run it, and again after every change | `fastblood dev` (`android`, `ios`, `web`) |
| Check everything before you say it works | `fastblood check` |
| Test the app only | `fastblood test` |
| Build it | `fastblood build` (`desktop`, `android`, `ios`, `web`) |

## Where things are

- `app/app.blood`: `State` (what is kept), `Msg` (what can happen), `on` (what a message changes), `draw` (what is seen).
- `app/<feature>.blood` and `app/<feature>_tests.blood`: one feature, its screen and logic, and its tests.
- `assets/`: the app's own files, read with `fx.asset`.
- `fastblood.json`: name, ID, version, language, window size.
- `.fastblood/`: FastBlood's own code. Read it to see what there is (`.fastblood/fast/`), never edit it: it is written again.

## Rules

- `draw` only shows the state. Everything that changes goes through a message and `on`.
- A row of a list shows ready-made text. Do not work out the whole entry to show its summary: that runs for every row, after every key.
- Every field of `State` has a default, so an older saved state still opens.
- The app can't open files or the network itself. It asks with `fx` and the answer comes as `Msg.Device`.
- Call a server with `fx.http(fast.Call.get(id, url))` or `.post`. Always handle `.No`: people are often offline.
- `State` is saved as plain text. A password goes in a `fast.Secret` with the field `fast.secret`, a token in a `fast.Live`: neither is saved. To stay signed in, `fx.keep` the renewal token.
- A new behavior starts with a test that fails.
