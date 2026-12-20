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
