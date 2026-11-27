#!/bin/sh
# Persist a local SECRET_KEY for `make dev`. Source this file.
# If SECRET_KEY is already set, leave it. Otherwise reuse or create
# $ROOT/.local/secret_key (gitignored).

if [ -n "${SECRET_KEY:-}" ]; then
	return 0 2>/dev/null || exit 0
fi

if [ -z "${ROOT:-}" ]; then
	echo "dev-secret.sh: ROOT is unset" >&2
	return 1 2>/dev/null || exit 1
fi

SECRET_FILE="$ROOT/.local/secret_key"
mkdir -p "$ROOT/.local"

if [ -f "$SECRET_FILE" ]; then
	SECRET_KEY="$(tr -d '[:space:]' <"$SECRET_FILE")"
	if [ ${#SECRET_KEY} -lt 32 ]; then
		echo "SECRET_KEY in $SECRET_FILE is too short (need 32+ characters)." >&2
		return 1 2>/dev/null || exit 1
	fi
	export SECRET_KEY
	return 0 2>/dev/null || exit 0
fi

if command -v openssl >/dev/null 2>&1; then
	SECRET_KEY="$(openssl rand -hex 32)"
else
	SECRET_KEY="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
fi
umask 077
printf '%s\n' "$SECRET_KEY" >"$SECRET_FILE"
export SECRET_KEY
echo "Wrote local SECRET_KEY to .local/secret_key (keep this file)."
