#!/bin/sh

set -ea

readonly MODULE="${1:-NIL}"

# Check and load required subscripts.
for f in "./scripts/libshutil/check.sh"  "./scripts/libshutil/realpath.sh" ; do
	if [ -f "${f}" ] ; then
		. "${f}"
	fi
done

# Defaulting and load baseconfig.
if [ -f "./conf.sh" ] ; then
	. "./conf.sh"
fi

## General definitions.
[ -z "${BASE_FRONTEND}" ] && BASE_FRONTEND="frontend"
[ -z "${BASE_BACKEND}"  ] && BASE_BACKEND="backend"
[ -z "${BASE_DOCKER}"   ] && BASE_DOCKER="docker"

## Backend specific.
[ -z "${BACKEND_PROJECT_NAME}" ] && BACKEND_PROJECT_NAME="project001"
[ -z "${BACKEND_TEMPLATE}"     ] && BACKEND_TEMPLATE="gogf"

## Frontend specific.
[ -z "${FRONTEND_PROJECT_NAME}" ] && FRONTEND_PROJECT_NAME="project001"
[ -z "${FRONTEND_TEMPLATE}"     ] && FRONTEND_TEMPLATE="purereact"

# Execute the selected module.
if [ -f "./scripts/module/${MODULE}.sh" ] ; then
	shift
	. "./scripts/module/${MODULE}.sh"
else
	echo "\"${MODULE}\" is an unknown module please type \"sh ${0} help\" for more information."
	exit 1
fi
