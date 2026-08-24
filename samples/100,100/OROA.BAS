10 !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
   !!             OROA.BAS                !!
   !!COMPUTER AUG. CASES IN OP. AND LOG.  !!
   !!            MANAGEMENT               !!
20 !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
   !!              AUTHORS                !!
   !!  WILLIAM BERRY & D. CLAY WHYBARK    !!
30 !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
   !!             PUBLISHER               !!
   !!           SOUTH-WESTERN             !!
40 !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
   !!        RSTS/11 VERSION BY           !!
   !!          DARRYL JOHNSON             !!
   !!          BENTLEY COLLEGE            !!
   !!             MAY 1973                !!
50 !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
100 &:&:& "ORO DEL MAR (A)":A=.2:B=.3:C=.4:F2=60:R0=10:
	S3,S4,S5,S6=1:I1%=1959
110 DIM P(20%),F1(24%),E0(20%),S(4%),D(4%),E(4%):
	MAT READ P:DATA 80,75,60,148,168,108,66,196,213,217,127,307
	,239,306,182,394,359,388,125,332
120 F=F2:R=R0:S(1%)=S3:S(2%)=S4:S(3%)=S5:S(4%)=S6:&:&:
	&:& "PRESENT VALUES ARE:":&:& "   01   A =";A:
	& "   02   B =";B:& "   03   C =";C:& "   04   F =";F:
	& "   05   R =";R:& "   06  S1 =";S(1%):
	& "   07  S2 =";S(2%)
130 & "   08  S3 =";S(3%):& "   09  S4 =";S(4%):& "   10  YR =";I1%
135 &:INPUT "DO YOU WANT TO MAKE ANY DATA CHANGES ";F$:
	I0%=ASCII(F$):IF I0%=78% THEN 200 ELSE
	IF I0%=89% THEN 150 ELSE &:
	& "PLEASE RESPOND WITH 'YES' OR 'NO'":GOTO 135
150 &:& "ENTER THE NUMBER OF THE VARIABLE  YOU WISH TO CHANGE AND":
	& "THE NEW VALUE SEPARATED BY COMMAS AFTER THE QUESTION MARK.":
	&:& "ENTER '0,0' WHEN YOU ARE FINISHED WITH CHANGES.":&
160 INPUT I0%,T:GOTO 200 IF I0%=0%:
	IF I0%<1% OR I0%>10% THEN &:& "VALID VARIABLE NUMBERS ARE '1'";:
	& " TO '10'. RE-ENTER THE LINE":&:GOTO 160
170 IF I0%=1% THEN A=T ELSE IF I0%=2% THEN B=T ELSE IF I0%=3% THEN C=T
	ELSE IF I0%=4% THEN F,F2=T ELSE IF I0%=5% THEN R,R0=T ELSE
	IF I0%=6% THEN S3,S(1%)=T ELSE IF I0%=7% THEN S4,S(2%)=T
175 IF I0%=8% THEN S5,S(3%)=T ELSE IF I0%=9% THEN S6,S(4%)=T
	ELSE IF I0%=10% THEN I1%=T
200 &:&:INPUT "DIRECT OUTPUT TO ";F$:F$="KB:" IF LEN(F$)=0%:
	OPEN F$ FOR OUTPUT AS FILE 1%:&#1% FOR I0%=1% TO 5%:
	&#1% "ORO DEL MAR (A)":&#1%:&#1%:
	&#1% "FORECAST OF 1964 PRODUCTION":&#1% "AND FORECAST ACCURACY"
205 &#1%:&#1%:&#1% "YEAR   QUARTER PROD.  FRCST    S       F      R":
	U$="#   #####  #####  ##.##"
210 F1(I%)=(F+R*I%)*S(I%) FOR I%=1% TO 4%:N1%=I1%:L2%=(1964-I1%)*4%:
	FOR I%=1% TO L2% STEP 4%:FOR J%=1% TO 4%:L%=I%+J%-1%:
	N%=L%+20%-L2%:N0%=L%+4%:F0=F:F=A*P(N%)/S(J%)+(1-A)*(F+R):
	R=C*(F-F0)+(1-C)*R:S(J%)=B*P(N%)/F+(1-B)*S(J%):
	F1(N0%)=(F+R*4)*S(J%)
215 D(J%)=P(N%):E(J%)=F1(L%):E0(L%)=F1(L%)-P(N%):NEXT J%:
	&#1%:&#1% USING "####",N1%:FOR M%=1% TO 4%:
	&#1% IF M%<>1%:&#1% TAB(10);:&#1% USING U$,M%,D(M%),E(M%),S(M%);:
	NEXT M%:&#1% USING "  ######",F;:&#1% USING "######",R:N1%=N1%+1%
220 NEXT I%:S1,S2=0:FOR I%=1% TO L2%:S1=S1+E0(I%):
	S2=S2+E0(I%)**2%:NEXT I%:X0=L2%:D0=X0*(X0-1):B0=S1/X0:
	V=(X0*S2-S1^2%)/D0:&#1%:S0=SQR(V):
	&#1%  USING "BIAS =######.###    STD. DEV =######.###",B0,S0:
	&#1%:&#1%:&#1% "FORECAST"
224 &#1%:&#1%:&#1% "QUARTER =       1         2         3         4":
	&#1%:L0%=L2%+1%:L1%=L2%+4%:&#1% USING "####       ",N1%;:
	&#1% USING "#######   ",F1(I%); FOR I%=L0% TO L1%:&#1%:
	&#1%:&#1% USING "FINAL VALUES ARE    F = #####",F
225 &#1% TAB(20);:&#1% USING "R = #####",R:FOR I%=1% TO 4%:
	&#1% TAB(19);:&#1% USING "S# = ##.##",I%,S(I%):NEXT I%:
	&#1% FOR I%=1% TO 5%:CLOSE 1%:END
