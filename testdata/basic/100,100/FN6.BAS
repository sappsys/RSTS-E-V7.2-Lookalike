1900 DEF FNY%(C%)
	: C%=B8%(3%,-C%) IF C%<0%
	: FNY% =
	B9%(1%,C%)=B9%(4%,C%) AND B9%(2%,C%)-1%<=B9%(6%,C%)/B9%(3%,C%)
	: FNEND
1910 DEF FNZ%(C%)
	: E8%=E8%+1% : E8$(E8%)='FNZ%'+NUM$(C%)
	: C%=B8%(3%,-C%) IF C%<0%
	: J8%=2%+B9%(6%,C%)/B9%(3%,C%) : I9%=B9%(4%,C%)
	: IF J8%>512%/B9%(3%,C%) THEN J8%=1% : I9%=I9%+1%
1930	FNZ%=FNG1%(C%,I9%,J8%)
	: E8%=E8%-1% : FNEND
1940 DEF FNB%(C%)
	: C%=B8%(3%,-C%) IF C%<0%
	: I8%=FNG1%(C%,1%,1%)
	: FIELD #C%, 6% AS I8$, 2% AS I8$
	: B9%(6%,C%)=B9%(3%,C%)*((511% AND CVT$%(I8$))-1%)
	: B9%(8%,C%)=-1%
	: FNEND
32767 I8%=FNC2%(0%) : END
