2800 DEF FNA1%(L9%,T8%)
	: E8%=E8%+1% : E8$(E8%)='FNA1%'+NUM$(L9%)+NUM$(T8%)
	: I8%=FNG1%(L9%,-1%,0%)
	: GOSUB 2050 : GOTO 2855 UNLESS L9%
2802 IF B9%(7%,A8%)=-20% THEN B9%(5%,L9%)=-1%
		: FIELD #L9%, B9%(6%,L9%)+1% AS I8$, 2% AS J8$, 1% AS K8$
		: GOTO 2820
2810	A9%=0% : GOSUB 2020
	: GOTO 2850 IF A9%<>-1%
	: B9%(5%,A8%)=-1%
2820	IF B9%(2%,A8%)<>8%
	THEN LSET J8$=CVT%$(B9%(1%,A8%)) : LSET K8$=CHR$(B9%(2%,A8%)+1%)
	: GOTO 2840
2830	LSET J8$=CVT%$(1%+B9%(1%,A8%)) : LSET K8$=CHR$(1%)
2840	FIELD #A8%, FNE1%(A8%)+4% AS I8$,
		2% AS D9$, 2% AS J8$, 1% AS K8$
	: B9%(7%,A8%)=-1%
2850	A9%=A8%(T8%)
	: LSET D9$=CVT%$(A9%(T8%))
	: LSET J8$=CVT%$(B9%(4%,A9%))
	: LSET K8$=CHR$(1%+B9%(6%,A9%)/B9%(3%,A9%))
	: B9%(5%,A8%)=-1%
2855	E8%=E8%-1% : FNEND
32767 I8%=FNC2%(0%) : END
