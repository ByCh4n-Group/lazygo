#!/bin/sh

case "${1}" in
	"init")
		libshutil_check_cmd "mkdir" "chmod" "go"

		exec sh "./scripts/init/backend.sh" -b "${BASE_BACKEND}" -t "${BACKEND_TEMPLATE}" -p "${BACKEND_PROJECT_NAME}" -i
	;;
	"list")
		exec sh "./scripts/init/backend.sh" -l
	;;
	"help")
		echo "==== Arguments, parameters and variable definitions for ${0} backend ===="
		echo ""
		echo "    # Variables you can declare in \"./conf.sh\":"
		echo "    TYPE    VAR               CURRENT"
		echo "    ----    ---               -------"
		echo "    path    BASE_BACKEND      ${BASE_BACKEND}"
		echo "    string  BACKEND_TEMPLATE  ${BACKEND_TEMPLATE}"
		echo ""
		echo "    # Arguments and parameters"
		echo "    NAME  DEFINITION"
		echo "    ----  ----------"
		echo "    init  init a project."
		echo "    list  list templates."
		echo "    help  show this helpfull text."
		echo ""
		echo "example usage:"
		echo "    ~$ BASE_BACKEND=backend sh ${0} backend init"
	;;
	*)
		echo "\"${1:-NIL}\" is an unknown option please type \"sh ${0} backend help\""
		return 1
	;;
esac
