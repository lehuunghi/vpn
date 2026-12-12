# Included after the generated shebang, options and role variable.
label="com.tn20.vpn20.$role"
if [[ "$role" == client ]]; then binary=vpn20-client; data='/Library/Application Support/VPN20Client'; else binary=vpn20; data='/Library/Application Support/VPN20'; fi
/bin/mkdir -p "$data/upgrade-backup"
/usr/sbin/chown root:wheel "$data" "$data/upgrade-backup"
/bin/chmod 0700 "$data" "$data/upgrade-backup"
/bin/launchctl bootout "system/$label" 2>/dev/null || true
if [[ -f "/usr/local/bin/$binary" ]]; then /bin/cp -p "/usr/local/bin/$binary" "$data/upgrade-backup/$binary"; fi
if [[ -f "/Library/LaunchDaemons/$label.plist" ]]; then /bin/cp -p "/Library/LaunchDaemons/$label.plist" "$data/upgrade-backup/$label.plist"; fi
