2600 DEF FNP2$(L9%,L9$)
	: E8%=E8%+1% : E8$(E8%)='FNP2$'+NUM$(L9%)
	: I8$=FNE2$('9805') UNLESS B8%(5%,L9%)
	: I8$=FNG2$(L9%)
	: LSET I8$=L9$ : LSET I8$=FNK1$(I8$,L9%)
	: B9%(5%,I8%)=-1
	: E8%=E8%-1% : FNEND
32767 I8%=FNC2%(0%) : END
