#!/bin/sh
# Copies the parts of Blood's phone hosts that a package or Xcode must compile from its own folder.
# usage: ./vendor.sh PATH_TO_BLOOD_CHECKOUT   (at the tag in templates/*/workspace.blood)
set -e
ui="$1/pkg/ui"
a=framework/hosts/android/native
rm -rf "$a" framework/hosts/ios/native && mkdir -p "$a/android/host" "$a/mac" "$a/java" framework/hosts/ios/native/mac
cp "$ui/android/AndroidApp.h" "$a/android/"
for f in "$ui"/android/host/*; do
  case "$f" in *_test.c|*/bootstrap_android.c|*/shaders|*/test_stubs) ;; *) cp "$f" "$a/android/host/" ;; esac
done
for f in ui_host_abi.h ui_host_abi_gen.h ui_clips.h ui_icons.h; do cp "$ui/$f" "$a/"; cp "$ui/$f" framework/hosts/ios/native/; done
cp "$ui/mac/ui_types.h" "$a/mac/"
cp "$ui"/android/java/org/bloodlang/ui/*.java "$a/java/"
for f in metal_mac.m ui_abi.h ui_types.h ui_types.metal.inc shaders.metal.inc shaders.metallib shaders_metallib.inc shaders_msl.h; do
  cp "$ui/mac/$f" framework/hosts/ios/native/mac/
done
cp "$ui/ios/BloodViewController.h" "$ui/ios/BloodViewController.m" framework/hosts/ios/native/
rm -rf framework/hosts/web/js && mkdir -p framework/hosts/web/js
for f in abi.js trap.js host.js render.js editor.js; do cp "$ui/web/js/$f" framework/hosts/web/js/; done
# window.js can't be asked for more than a frame. This adds three ways to, for framework/hosts/web/window.js.
sed '/^    get dead() { return dead },$/r tools/window_more.js' "$ui/web/js/window.js" > framework/hosts/web/js/blood_window.js
grep -q '^    ask: ' framework/hosts/web/js/blood_window.js
cp "$ui/linux/shaders.wgsl.inc" framework/hosts/web/js/ui.wgsl
cp "$1/LICENSE" framework/hosts/web/js/LICENSE
cp "$1/LICENSE" "$a/LICENSE"; cp "$1/LICENSE" framework/hosts/ios/native/LICENSE
