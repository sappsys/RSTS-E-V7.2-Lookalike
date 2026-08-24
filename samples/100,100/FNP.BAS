2540 DEF FNP%(F$)
	: E8%=E8%+1% : E8$(E8%)='FNP% '+F$:FNP%=0%
	: N9%=FNO1%(0%,-1%,F$,-8%)
	: IF FNN1(N9%)=0. THEN N9%=FNC2%(N9%) ELSE
	  I9%=FNB%(N9%)
	: FIELD #N9%, 2%*B9%(3%,N9%)-5% AS I8$, 2% AS I8$
	: FNP%=64%*N9%+FNO1%(0%,CVT$%(I8$),'',-8%)
2545	E8%=E8%-1% : FNEND
32767 I8%=FNC2%(0%) : END
