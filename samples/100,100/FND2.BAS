6005	DEF FND2$(D$) : E8%=E8%+1% : E8$(E8%)="FND2$ "+D$ :
	D$=CVT$$(D$,-1%) :
	I8%=INSTR(1%,D$,'-') :
	I9%=INSTR(I8%+1%,D$,'-') :
	I9%=VAL(RIGHT(D$,I9%+1%)) IF I9%
6006	I9%=I9%-1900% IF I9% > 100% :
	IF I9% < 88% THEN J8%=0%
	ELSE J8%=NOT 32767% :
	     I9%=I9%-88%
6007	FND2$=CVT%$((VAL(LEFT(D$,I8%-1%))-1%)
	+ 31%*(INSTR(1%,'ANEBARPRAYUNULUGEPCTOVEC',MID(D$,I8%+2%,2%))/2%)
	+ 372%*I9%+J8% )
	: E8%=E8%-1% : FNEND
32767 I8%=FNC2%(0%) : END
