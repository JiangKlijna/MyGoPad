package bowpadlang

// Forth word lists from Properties.ini [lang_Forth] Keywords1-6.
// Lexilla WordList is case-sensitive; LexForth lowercases the current word.
var (
	forthWordControl = bowPadExactWordSet(`again begin case do else endcase endof if loop of repeat then until  while [if] [else] [then] ?do`)
	forthWordKeyword = bowPadExactWordSet(`dup drop rot swap over @ ! 2@ 2! 2dup 2drop 2swap 2over nip r@ >r r> 2r@ 2>r 2r> 0= 0< sp@ sp! w@ w! c@ c! < > = <> 0<>space spaces key? key throw catch abort */ 2* /mod cell+ cells char+ chars move erase dabs title hex decimal hold <# # #s #> sign d. . u. dump (.") >number ' immediate exit recurse unloop leave here allot , c, w, compile, branch, ret, lit, dlit, ?branch, ", >mark >resolve1 <mark >resolve align aligned user-allot user-here header does> smudge hide :noname last-word ?error error2 find1 sfind set-current get-current definitions get-order forth only set-order also previous voc-name. order latest literal 2literal sliteral cliteral ?literal1 ?sliteral1 hex-literal hex-sliteral ?literal2 ?sliteral2 source endofchunk charaddr peekchar isdelimiter getchar ondelimiter skipdelimiters onnotdelimiter skipword skipupto parseword nextword parse skip console-handles refill depth ?stack ?comp word interpret bye quit main1 evaluate include-file included >body +word wordlist class! class@ par! par@ id. ?immediate ?voc immediate voc wordbyaddrwl wordbyaddr nlist words save options /notransl ansi>oem accept emit cr type ekey? ekey ekey>char externtask erase-imports modulename moduledirname environment? drop-exc-handler set-exc-handler halt err close-file create-file create-file-shared open-file-shared delete-file file-position file-size open-file read-file reposition-file dos-lines unix-lines read-line write-file resize-file write-line allocate free resize start suspend resume stop pause min max true false asciiz> r/o w/o ;class endwith or and /string search compare export ;module space`)
	forthWordDefword = bowPadExactWordSet(`variable create : value constant vm: m: var dvar chars obj constr: destr: class: object: pointer user user-create user-value vect wndproc: vocabulary -- task: cez: module:`)
	forthWordPre1    = bowPadExactWordSet(`char [char] postpone with ['] to [compile] char ascii \'`)
	forthWordPre2    = bowPadExactWordSet(`require winapi:`)
	forthWordString  = bowPadExactWordSet(`s" abort" z" " ." c"`)
)
