#!/bin/sh
# Builds xinput1_4.dll, the menu over the game. The app has the finished file in it, so this is only
# needed after a change here. It needs git and Zig 0.17 (pip install ziglang==0.17.1).
set -e
cd "$(dirname "$0")"
work=${WORK:-$(mktemp -d)}
[ -d "$work/imgui" ] || git clone -q --depth 1 --branch v1.93.1 https://github.com/ocornut/imgui "$work/imgui"
i=$work/imgui
python3 -m ziglang c++ -target x86_64-windows-gnu -shared -O2 -s -fno-sanitize=undefined -std=c++17 -fms-extensions -Wall -Wno-c23-extensions -Wno-missing-braces \
	-DUNICODE -DNDEBUG -DIMGUI_USER_CONFIG='"imconfig_overlay.h"' -DD3DCompile=overlay_compile -I. -I"$i" -I"$i/backends" \
	hooks.cpp game.cpp menu.cpp "$i/imgui.cpp" "$i/imgui_draw.cpp" "$i/imgui_tables.cpp" "$i/imgui_widgets.cpp" "$i/backends/imgui_impl_dx11.cpp" \
	xinput1_4.def -luser32 -o "${1:-xinput1_4.dll}"
rm -f ./*.lib ./*.pdb
