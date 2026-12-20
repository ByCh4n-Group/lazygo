libshutil_check_cmd() {
	s=0
	for c in "${@}" ; do
		if ! command -v "${c}" ; then
			echo "[!] required command \"${c}\" not found!"
			s=1
		fi
	done
	[ "${s}" -ne 0 ] && echo "[x] required command/s not found.."
	return "${s}"
}
