package bowpadlang

// Lout word lists from Properties.ini [lang_Lout] Keywords1-3.
// LexLout looks up GetCurrent() without lowercasing (exact match).
var (
	loutWordKeywords  = bowPadExactWordSet(`@optgall @fontdef @family @face @name @metrics @extrametrics @mapping @recode @filter @filterin @filterout @filtererr @common @rump @meld @insert @oneof @next @plus @minus @wide @high @hshift @vshift @beginheadercomponent @endheadercomponent @setheadercomponent @clearheadercomponent @onecol @onerow @hmirror @vmirror @hscale @vscale @hcover @vcover @scale @kernshrink @hcontract @vcontract @hlimited @vlimited @hexpand @vexpand @starthvspan @starthspan @startvspan @hspan @vspan @padjust @hadjust @vadjust @rotate @background @includegraphic @sysincludegraphic @graphic @linksource @linkdest @urllink @plaingraphic @verbatim @rawverbatim @case @yield @backend @char @font @space @yunit @zunit @break @underline @setcolour @setcolor @setunderlinecolour @setunderlinecolor @settexture @outline @language @currlang @currfamily @currface @curryunit @currzunit @lenv @@a @@b @@c @@d @@e @lclos @@v @luse @leo @open @use @notrevealed @tagged @database @sysdatabase @include @sysinclude @includegraphicrepeated @sysincludegraphicrepeated @prependgraphic @sysprependgraphic @target @null @pagelabel @galley @forcegalley @linput @split @tag @key @optimize @merge @enclose @begin @end @moment @second @minute @hour @day @month @year @century @weekday @yearday @daylightsaving @setcontext @getcontext`)
	loutWordKeywords2 = bowPadExactWordSet(`&&& && & ^// ^/ ^|| ^| ^& // / || |`)
	loutWordKeywords3 = bowPadExactWordSet(`def langdef force horizontally into extend import export precedence associativity left right body macro named compulsory following preceding foll_or_prec now`)
)
