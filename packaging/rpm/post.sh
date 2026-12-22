/usr/bin/update-mime-database /usr/share/mime >/dev/null 2>&1 || :
/usr/bin/update-desktop-database /usr/share/applications >/dev/null 2>&1 || :
/usr/libexec/ease-register-sessions || :
exit 0
