1950 DEF FNP$(C%)
	: C%=B8%(3%,-C%) IF C%<0%
	: IF B9%(8%,C%) THEN FNP$=STRING$(3%,0%)
	ELSE FNP$=CVT%$(B9%(4%,C%))+CHR$(1%+B9%(6%,C%)/B9%(3%,C%))
1955	FNEND
32767 I8%=FNC2%(0%) : END
