#!/bin/sh
# Load gitignored .env files for make dev / make erd. Source this file
# from the bugdocket directory (or with ROOT set).
#
# Precedence, highest first: existing environment, bugdocket/.env, parent .env.

_env_root=${ROOT:-}
if [ -z "$_env_root" ]; then
	_env_root=$(pwd)
fi
_env_parent=$(cd "$_env_root/.." && pwd)

_env_orig=$(env | cut -d= -f1)

_env_orig_has() {
	printf '%s\n' "$_env_orig" | grep -Fxq "$1"
}

_env_apply_file() {
	_env_file=$1
	[ -f "$_env_file" ] || return 0
	while IFS= read -r _env_line || [ -n "$_env_line" ]; do
		_env_line=$(printf '%s' "$_env_line" | tr -d '\r')
		while [ "$_env_line" != "${_env_line# }" ] || [ "$_env_line" != "${_env_line#	}" ]; do
			_env_line=${_env_line# }
			_env_line=${_env_line#	}
		done
		case $_env_line in
		'' | \#*) continue ;;
		esac
		case $_env_line in
		export\ *) _env_line=${_env_line#export } ;;
		esac
		case $_env_line in
		*=*) ;;
		*) continue ;;
		esac
		_env_key=${_env_line%%=*}
		_env_val=${_env_line#*=}
		case $_env_key in
		'' | [0-9]* | *[!A-Za-z0-9_]*) continue ;;
		esac
		if _env_orig_has "$_env_key"; then
			continue
		fi
		case $_env_val in
		\"*\")
			_env_val=${_env_val#\"}
			_env_val=${_env_val%\"}
			;;
		\'*\')
			_env_val=${_env_val#\'}
			_env_val=${_env_val%\'}
			;;
		esac
		export "$_env_key=$_env_val"
	done <"$_env_file"
	unset _env_file _env_line _env_key _env_val
}

_env_apply_file "$_env_parent/.env"
_env_apply_file "$_env_root/.env"
unset _env_root _env_parent _env_orig
