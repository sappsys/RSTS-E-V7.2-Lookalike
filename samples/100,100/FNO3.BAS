2100 DEF FNO3%(L8%,T8%,T8$)
	: E8%=E8%+1% : E8$(E8%)='FNO3%'+NUM$(L8%)+NUM$(T8%)+T8$
2110	DIM A8%(20%),A9%(20%)
	: L8%=B8%(3%,-L8%) IF L8%<0%
	: I8$=FNE2$('9870') UNLESS B9%(9%,L8%)
	: I8%=FNO1%(0%,B9%(9%,L8%),'',-9%) UNLESS B9%(7%,L8%)
	: I8$ = FNE2$('9910') UNLESS B9%(7%,L8%)
	: A8%=B9%(7%,L8%)
	: B8%=1% : R8%=2%
2120	WHILE B8%<>0%
	: FIELD #A8%, FNG1%(A8%,B8%,R8%)+1% AS I8$, 2% AS J8$, 1% AS K8$
	: B8%=CVT$%(J8$) : R8%=ASCII(K8$)
2130	FOR I9%=4% TO 34% STEP 30%
	: FIELD #A8%, B9%(6%,A8%)+I9% AS I8$,
		2% AS J8$, 26% AS I9$, 2% AS J9$
	: IF T8% THEN GOTO 2150 IF CVT$%(J8$)=T8%
		 ELSE GOTO 2150 IF I9$=T8$
2140	NEXT I9%
	: NEXT
	: I8$=FNE2$('9910')
2150	GOTO 2160 IF CVT$%(J8$)=A9%(A8%)
		 AND CVT$%(J9$)=B9%(9%,A8%(A8%))
		 FOR A8%=1% UNTIL A8%>A8%(0%)
	: I8$=FNE2$('9850') IF A8%>20%
	: A8%(0%)=A8%
	: A9%(A8%)=CVT$%(J8$)
	: A8%(A8%)=FNO1%(0%,CVT$%(J9$),'',-8%)
2160	FNO3%=A8% : E8%=E8%-1% : FNEND
32767 I8%=FNC2%(0%) : END
