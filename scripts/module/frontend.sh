case "${1}" in
    "init")
        libshutil_check_cmd "mkdir" "chmod" "bun"

		exec sh "./scripts/init/frontend.sh" -b "${BASE_FRONTEND}" -t "${FRONTEND_TEMPLATE}" -p "${FRONTEND_PROJECT_NAME}" -i
    ;;
    "list")
        exec sh "./scripts/init/frontend.sh" -l
    ;;
    "help")
        echo "==== Arguments, parameters and variable definitions for ${0} frontend ===="
        echo ""
        echo "    # Variables you can declare in \"./conf.sh\":"
        echo "    TYPE    VAR                CURRENT"
        echo "    ----    ---                -------"
        echo "    path    BASE_FRONTEND      ${BASE_FRONTEND}"
        echo "    string  FRONTEND_TEMPLATE  ${FRONTEND_TEMPLATE}"
        echo ""
        echo "    # Arguments and parameters"
        echo "    NAME  DEFINITION"
        echo "    ----  ----------"
        echo "    init  init a project."
        echo "    list  list templates."
        echo "    help  show this helpfull text."
        echo ""
        echo "example usage:"
        echo "    ~$ BASE_FRONTEND=frontend sh ${0} frontend init"
    ;;
    *)
        echo "\"${1:-NIL}\" is an unknown option please type \"sh ${0} frontend help\""
        return 1
    ;;
esac