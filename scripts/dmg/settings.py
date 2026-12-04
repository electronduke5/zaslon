# dmgbuild settings for dist/Zaslon-macos.dmg; build-mac.sh passes the app path as -D app=...
# Positions must match scripts/dmg/background.py.
import os.path

application = defines.get("app", "dist/Zaslon.app")  # noqa: F821 (dmgbuild provides defines)
appname = os.path.basename(application)

format = "UDZO"
filesystem = "HFS+"
files = [application]
symlinks = {"Applications": "/Applications"}

background = os.path.join("scripts", "dmg", "background.tiff")
icon_locations = {appname: (160, 175), "Applications": (440, 175)}
window_rect = ((200, 160), (600, 380))
default_view = "icon-view"
show_status_bar = False
show_tab_view = False
show_toolbar = False
show_pathbar = False
show_sidebar = False
icon_size = 112
text_size = 13
