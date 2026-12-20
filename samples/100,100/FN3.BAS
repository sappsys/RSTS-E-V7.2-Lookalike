1700 DEF FNS1$(L8%,H8$)
	: E8%=E8%+1% : E8$(E8%)='FNS1$'+NUM$(L8%)+H8$
	: R8%=B8%(4%,L8%) : T9%=2%
	: R8$=FNE2$('9945') UNLESS R8%
	: FIELD #R8%, 2% AS S9$, 1% AS T9$, 1% AS R8$
1720	H8%=T9%
	: I8%=FNG1%(R8%,H8%,1%)
	: S9%,T9%,B9%(2%,R8%)=ASCII(T9$)
	: T8%,B9%(3%,R8%)=ASCII(R8$)
	: R9%=0%
1730	S8%=(R9%+S9%)/2%
	: FIELD #R8%, S8%*T8%+4% AS T8$, T8% AS T8$
	: GOTO 1750 IF R9%=S8%
	: IF H8$<=T8$ THEN S9%=S8% ELSE R9%=S8%
1740	GOTO 1730
1750	S8%=S8%+1% IF H8$>T8$
	: T9%=CVT$%(S9$)+S8%
	: GOTO 1720 IF T9%<>S8%
	: B9%(6%,R8%)=S8%
	: FNS1$=FNS3$(L8%)
	: E8%=E8%-1% : FNEND
1800 DEF FNS3$(L8%)
	: E8%=E8%+1% : E8$(E8%)='FNS3$'+NUM$(L8%)
1810	R8%=B8%(4%,L8%) : S8%=B9%(6%,R8%)
	: S9%=B9%(4%,R8%)+1% : T8%=B9%(3%,R8%)
	: FIELD #R8%, 2% AS R8$, 1% AS R8$, 1% AS R9$
1820	FOR S9%=S9% WHILE S8%>=B9%(2%,R8%)
	: I8%=FNG1%(R8%,S9%,1%)
	: B9%(2%,R8%)=ASCII(R8$) : B9%(3%,R8%)=ASCII(R9$)
	: S8%=0%
1830	NEXT S9%
	: FIELD #R8%, S8%*T8%+4% AS R8$, T8%-3% AS M8$, 2% AS R8$, 1% AS R9$
	: R9%=ASCII(R9$)
	: IF T8%>0% THEN B9%(6%,R8%)=1%+S8%
		: IF R9% THEN R9%=FNG1%(-L8%,CVT$%(R8$),R9%)
			: IF B9%(8%,B8%(3%,L8%)) THEN 1810 ELSE
			  IF M8$<>FNK1$(FNG2$(L8%),L8%) THEN 1810
				ELSE FNS3$=M8$ : GO TO 1840
1835	B9%(3%,R8%)=0% : FNS3$=CHR$(-1%)
1840	E8%=E8%-1% : FNEND
32767 I8%=FNC2%(0%) : END
