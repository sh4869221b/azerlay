import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


class WaylandSessionTests(unittest.TestCase):
    @unittest.skipUnless(os.geteuid() != 0 and all(shutil.which(tool) for tool in
                         ('sway', 'dbus-run-session', 'dbus-send')), 'Requires non-root Sway and D-Bus')
    def test_session_excludes_host_portal_activation(self):
        launcher = Path(__file__).resolve().parents[1] / 'test-wayland.sh'
        with tempfile.TemporaryDirectory() as data:
            services = Path(data) / 'dbus-1/services'
            services.mkdir(parents=True)
            portal = 'org.freedesktop.portal.Desktop'
            (services / f'{portal}.service').write_text(
                f'[D-BUS Service]\nName={portal}\nExec=/bin/false\n')
            names = subprocess.check_output([
                launcher, 'dbus-send', '--session', '--print-reply',
                '--dest=org.freedesktop.DBus', '/org/freedesktop/DBus',
                'org.freedesktop.DBus.ListActivatableNames',
            ], env=dict(os.environ, XDG_DATA_HOME=data), text=True, timeout=15)
            self.assertIn('org.freedesktop.DBus', names)
            self.assertNotIn(portal, names)
            self.assertNotIn('org.freedesktop.impl.portal.', names)
