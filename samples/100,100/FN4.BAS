2200 DEF FNA%(F%,A$)
	: F%=B8%(3%,-F%) IF F%<0%
	: I8%=FNO3%(F% AND 15%,0%,A$)
	: FNA%=1024%*I8%+64%*(F% AND 15%)+48%+A8%(I8%)
	: FNEND
32767 I8%=FNC2%(0%) : END
