libshutil_realpath() {
    if [ -d "${1}" ]; then
        ( 
        	CDPATH="" cd -- "${1}" && pwd -P
        )
    elif [ -e "$1" ]; then
        case "$1" in
            */*)
                (
                	CDPATH="" cd -- "${1%/*}" && echo "$(pwd -P)/${1##*/}"
                )
                ;;
            *)
                echo "$(pwd -P)/${1}"
                ;;
        esac
    else
        return 1
    fi
}
