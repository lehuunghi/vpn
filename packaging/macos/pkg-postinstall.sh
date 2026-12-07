# Included after the generated shebang, options and role variable.
label="com.tn20.vpn20.$role"
if [[ "$role" == client ]]; then binary=vpn20-client; data='/Library/Application Support/VPN20Client'; name='VPN20 Client'; else binary=vpn20; data='/Library/Application Support/VPN20'; name='VPN20 Server'; fi
/usr/sbin/chown root:wheel "/usr/local/bin/$binary" "/Library/LaunchDaemons/$label.plist"
/bin/chmod 0755 "/usr/local/bin/$binary" "/Applications/$name.app/Contents/MacOS/VPN20"
/bin/chmod 0644 "/Library/LaunchDaemons/$label.plist"
/bin/launchctl bootstrap system "/Library/LaunchDaemons/$label.plist"
for ((i=0;i<30;i++)); do
  if [[ "$role" == client ]]; then
    if /usr/local/bin/vpn20-client status >/dev/null 2>&1; then exit 0; fi
  elif /usr/local/bin/vpn20 healthcheck >/dev/null 2>&1; then exit 0
  fi
  sleep 1
done
echo 'VPN20 failed readiness; data retained. Restoring previous binary if available.' >&2
if [[ -f "$data/upgrade-backup/$binary" ]]; then
  /bin/launchctl bootout "system/$label" 2>/dev/null || true
  /usr/bin/install -m 0755 "$data/upgrade-backup/$binary" "/usr/local/bin/$binary"
  if [[ -f "$data/upgrade-backup/$label.plist" ]]; then /usr/bin/install -m 0644 "$data/upgrade-backup/$label.plist" "/Library/LaunchDaemons/$label.plist"; fi
  /bin/launchctl bootstrap system "/Library/LaunchDaemons/$label.plist"
fi
exit 1
