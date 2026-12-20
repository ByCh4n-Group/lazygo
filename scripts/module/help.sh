echo "Lazy GO - easy and fast project base templating for golang."
echo ""
echo "======================="
echo "|| Available modules ||"
echo "======================="
echo ""
for f in "backend" "frontend" ; do
	if [ -f "./scripts/module/${f}.sh" ] ; then
		set -- "help"
		echo "***** ${f} *****"
		. "./scripts/module/${f}.sh"
		echo ""
	fi
done
echo "General usage of ${0}:"
echo "    ~$ <OPTION_VARIABLE>=<value> sh ${0} <module> <par>..."
