#!/bin/bash
# scripts/restart-shares: the shares running in the background start again with the tailshare on PATH,
# on the same port, with the same options and the time they have left.
source "$(dirname "$0")/lib.sh"

restart() {
	ln -sf "$TAILSHARE" "$SANDBOX/bin/tailshare"
	run "$ROOT/scripts/restart-shares" "$@"
}

record_of() {
	sed -n "s/^$2=//p" "$TAILSHARE_STATE_DIR/$1"
}

test_restart_keeps_ports_options_and_time() {
	echo hi > "$FILES/a b.txt"
	start_app
	run "$TAILSHARE" -d -q -t 10m -p 20443 --allow alice@example.com "$FILES/a b.txt"
	assert_status 0
	run "$TAILSHARE" -d -q -t 0 -p 21443 "http://127.0.0.1:$APP_PORT/page"
	assert_status 0
	local old_file old_app
	old_file="$(record_of 20443 pid)" old_app="$(record_of 21443 pid)"
	STARTED="$STARTED $old_file $old_app"

	restart
	assert_status 0
	assert_contains "$out" "Restarted 2, left 0, failed 0."
	local pid
	for pid in $old_file $old_app; do
		gone "$pid" || fail "the old share (pid $pid) is still running"
	done
	STARTED="$STARTED $(record_of 20443 pid) $(record_of 21443 pid)"
	assert_eq "$(record_of 20443 url)" "https://host.example.ts.net:20443/a%20b.txt" "URL on 20443"
	assert_eq "$(record_of 21443 url)" "https://host.example.ts.net:21443/page" "URL on 21443"
	assert_eq "$(record_of 21443 expires)" "" "expiry of a share without one"
	local left
	left="$(python3 -c 'import sys, time; from datetime import datetime; print(round(datetime.strptime(sys.argv[1], "%Y-%m-%dT%H:%M:%S%z").timestamp() - time.time()))' "$(record_of 20443 expires)")"
	((left > 500 && left <= 600)) || fail "seconds left after the restart: $left"
	# --allow came along
	assert_eq "$(fetch 20443 "/a%20b.txt" "Tailscale-User-Login: bob@example.com")" 403 "GET as bob"
	assert_eq "$(fetch 20443 "/a%20b.txt" "Tailscale-User-Login: alice@example.com")" 200 "GET as alice"

	run "$TAILSHARE" --stop all
	assert_status 0
	assert_clean
}

test_restart_leaves_secret_and_terminal_shares() {
	echo hi > "$FILES/a.txt"
	run "$TAILSHARE" -d -q --secret -p 20443 "$FILES/a.txt"
	assert_status 0
	local secret
	secret="$(record_of 20443 pid)"
	start_foreground -t 0 -p 21443 "$FILES/a.txt"
	STARTED="$STARTED $secret"

	restart --dry-run
	assert_status 0
	assert_contains "$out" "20443: left as it is: --secret: its URL would change"
	assert_contains "$out" "21443: left as it is: started in a terminal; restart it there"
	restart
	assert_contains "$out" "Restarted 0, left 2, failed 0."
	assert_eq "$(record_of 20443 pid)" "$secret" "the share with --secret"
	assert_eq "$(record_of 21443 pid)" "$FG_PID" "the share in a terminal"

	run "$TAILSHARE" --stop all
	assert_status 0
	assert_clean
}

test_restart_leaves_shares_that_would_not_start_again() {
	echo hi > "$FILES/a.txt"
	start_app
	local app="${STARTED##* }" # start_app adds the app last
	run "$TAILSHARE" -d -q -p 20443 "http://127.0.0.1:$APP_PORT/"
	assert_status 0
	run "$TAILSHARE" -d -q -p 21443 "$FILES/a.txt"
	assert_status 0
	local share_app share_file
	share_app="$(record_of 20443 pid)" share_file="$(record_of 21443 pid)"
	STARTED="$STARTED $share_app $share_file"
	# The app stops, the file goes; the shares go on, and would not start again
	kill "$app"
	wait_until 5 gone "$app"
	rm "$FILES/a.txt"

	restart
	assert_status 0
	assert_contains "$out" "20443: left as it is: nothing answers at http://127.0.0.1:$APP_PORT/ now"
	assert_contains "$out" "21443: left as it is: $FILES/a.txt is gone"
	assert_eq "$(record_of 20443 pid)" "$share_app" "the share of the app"
	assert_eq "$(record_of 21443 pid)" "$share_file" "the share of the file"
	run "$TAILSHARE" --stop all
	assert_clean
}

run_tests
