2020	B9%(7%,A8%),I8%=B9%(7%,A8%)-1%
	: GOTO 2040 IF I8%>-14%
	:   FIELD #A8%, B9%(6%,A8%)+1% AS I8$, 2% AS J8$, 1% AS K8$
	:   IF ASCII(K8$)=0% THEN A9%=-1% : B9%(7%,A8%)=-20% : RETURN
2030	I9%=FNG1%(A8%,CVT$%(J8$),ASCII(K8$))
	: B9%(7%,A8%),I8%=-2%
2040	FIELD #A8%, B9%(6%,A8%)-6%-5%*I8% AS I8$,
		2% AS D9$, 2% AS J8$, 1% AS K8$
	: GOTO 2020 IF A9%<>CVT$%(D9$)
	: RETURN
2050 L9%=B8%(3%,-L9%) IF L9%<0%
	: A8%=B9%(7%,L9%)
	: I8$=FNE2$('9890') UNLESS A8% AND L9%>0% AND A8%(T8%)<>0%
2052	IF B9%(8%,L9%) THEN L9%=0%
	ELSE IF B9%(7%,A8%)=0%
	THEN  FIELD #L9%, B9%(6%,L9%)+1% AS I8$, 2% AS I8$, 1% AS I9$
		: IF ASCII(I9$)=0% THEN B9%(7%,A8%)=-20%
		ELSE B9%(7%,A8%)=-1% : I8%=FNG1%(A8%,CVT$%(I8$),ASCII(I9$))
2055	RETURN
32767 I8%=FNC2%(0%) : END
