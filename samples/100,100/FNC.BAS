2600 DEF FNP2$(L9%,L9$)
	: E8%=E8%+1% : E8$(E8%)='FNP2$'+NUM$(L9%)
	: I8$=FNE2$('9805') UNLESS B8%(5%,L9%)
	: I8$=FNG2$(L9%)
	: LSET I8$=L9$ : LSET I8$=FNK1$(I8$,L9%)
	: B9%(5%,I8%)=-1
	: E8%=E8%-1% : FNEND
2700 DEF FNE1%(L8%)
	: E8%=E8%+1% : E8$(E8%)='FNE1%'+NUM$(L8%)
	: L8%=B8%(3%,-L8%) IF L8%<0%
	: I8$=FNE2$('9870') UNLESS B9%(9%,L8%)
	: I8$=FNE2$('9875') UNLESS B9%(12%,L8%)=-1%
2710	B9%(2%,L8%)=B9%(2%,L8%)+1%
	: I8%=B9%(1%,L8%)
	: IF B9%(2%,L8%)>512%/B9%(3%,L8%) THEN B9%(2%,L8%)=1%
	: B9%(1%,L8%),I8%=1%+I8%
	: PUT #L8%, RECORD I8% IF B9%(9%,L8%)<=0%
2720	B9%(11%,L8%)=-B9%(11%,L8%)
	: FIELD #L8%, FNG1%(L8%,I8%,B9%(2%,L8%)) AS I8$, 1% AS I8$
	: B9%(11%,L8%)=-B9%(11%,L8%)
	: LSET I8$=CHR$(0%)
	: B9%(5%,L8%)=-1% : B9%(8%,L8%)=0% : FNE1%=B9%(6%,L8%)
	: E8%=E8%-1% : FNEND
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
2900 DEF FNI1$(F%)
	: E8%=E8%+1% : E8$(E8%)='FNI1$'+NUM$(F%)
	: Y9%=B8%(3%,F%)
	: GO TO 2915 IF B9%(8%,Y9%)
	: H8$=FNK1$(FNG2$(F%),F%)+FNP$(-F%)
	: V9%=B9%(11%,Y9%)
	: B9%(11%,Y9%)=-V9% IF V9% > 0%
2903	  I8$=FNS1$(F%,H8$)
	: I8%=B8%(4%,F%)
	: FIELD #I8%, 2% AS I8$, 1% AS K9$, 1% AS K8$
	: K9%=ASCII(K9$) : K8%=ASCII(K8$)
2910	I8$=FNE2$('9941') IF K9%>=508%/K8%
	: J9%=K8%*(B9%(6%,I8%)-1%) : I9%=K9%*K8%-J9%
        : FIELD #I8%, 4%+J9% AS I8$, K8% AS I9$, I9% AS J9$
	: FIELD #I8%, 4%+J9% AS I8$, I9% AS K8$
2913	RSET J9$=K8$ : LSET I9$=H8$ : LSET K9$=CHR$(1%+K9%)
	: B9%(5%,I8%)=-1%
	: I8%=FNG1%(-F%,
		CVT$%(RIGHT(H8$,LEN(H8$)-2%)),
		ASCII(RIGHT(H8$,LEN(H8$))))
	: B9%(11%,Y9%)=V9%
2915	E8%=E8%-1
	: FNEND
32767 I8%=FNC2%(0%) : END
