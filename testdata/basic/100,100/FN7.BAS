2500 DEF FNC%(X%)
	: I8%=FNC2%(X%/64%) IF X% UNLESS X% AND 48%
	: FNC%=0%
	: FNEND
2520 DEF FNS%(F%)=64%*FNO2%(B8%(0%,F%),'',6%)+32%+B8%(3%,F%)
32767 I8%=FNC2%(0%) : END
