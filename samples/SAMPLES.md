# Sample programs

Seeded onto a new disk from this tree (`samples.go`). Rebuild the binary after you edit them.

| Account | Source | What is there |
|---------|--------|----------------|
| `[1,2]` SYSTEM | `cusps/`, `samples/1,2/` | Library CUSPs; `NOTICE.TXT`, `LOGIN.TXT` |
| `[1,9]` LIBRARY | `demos/` | `COMP.BAS` exerciser, `DATA.BAS` virtual-array demo, `WHOAMI.BAS`/`.BAC`, `LOGIN.TXT` |
| `[100,100]` GUEST | `samples/100,100/` | Games, language demos, and DECUS BASIC-PLUS that **compile** here |
| `[200,200]` DEMO | `samples/200,200/` | `HELLO.BAS`, `SIEVE.BAS` |

On the running system, `TYPE README.TXT` in `[100,100]` is the short in-account list. This file is the catalog.

DECUS listings came from the [RSTS-11 library on trailing-edge](https://pdp-11.trailing-edge.com/rsts11/index.html). Package `.DOC` / `.RNO` files were **not** copied (only `.BAS` that loaded). Notes in the catalog are REM / `PRINT` text from the source, not the original DECUS write-up.

## Do they actually run?

**No. Compile is not the same as doing the job.** Every guest `.BAS` **loads and compiles**. A smoke `RUN` (no typed answers, missing data files, 1.5s cap) of the 789 guest BASIC programs:

| Smoke result | Count | Meaning |
|--------------|------:|---------|
| ran to END | 72 | Finished without a BASIC error. Many of these are fragments, CHAIN targets, or print-and-stop. |
| stopped at INPUT | 335 | Started and asked for a line. The real task was not played through. |
| needs a file | 266 | `OPEN` / `CHAIN` / `OLD` of a name that is not in this account (data files, other modules). |
| BASIC error | 115 | Runtime error (I/O, undefined FN, too many iterations, …). |
| hung | 1 | Still running after 1.5s (`LOGMOD.BAS`). |

Programs **written for this system** (the original guest games, language demos, `PK`, `MITM`, Donini `BUNNY` / `PICTUR` / `BLKJK` / `CUKALK` / `THEORM`) have separate tests that `RUN` them with canned answers. Those are the ones known to perform the task.

The DECUS set is a 1970s library: payroll, student records, COSAP statistics, Ahl games, plotters, editors. A lot of it wants data files, other programs via `CHAIN`, a real LP:/HP plotter, or SYS/PEEK that only made sense on that site's machine. They are here because they are legal BASIC-PLUS on this interpreter, not because each one was walked through as a user.

## Written for this system — `[100,100]`

OLD *name* then RUN, unless noted. These are run-tested except where a live keyboard or a second job is the point.

| Program | What it does |
|---------|----------------|
| `HELLO` | Login greeting: date, time, and a pointer at README.TXT. |
| `GUESS` | Guess a number from 1 to 100. |
| `NIM` | 21 matches; take 1–3 each turn. |
| `HANGMN` | Hangman. |
| `TICTAC` | Tic-tac-toe; you are X. |
| `LANDER` | Text lunar lander. |
| `WUMPUS` | Hunt the Wumpus. |
| `BLACKJ` | Blackjack (this system's version). |
| `SLOTS` | Slot machine. |
| `ACEY` | Acey-deucey card bet. |
| `FIB` | Print N Fibonacci numbers. |
| `STARS` | Print a triangle of asterisks. |
| `TABLE` | 5×5 multiplication table. |
| `NOTE` | Write MEMO.TXT and read it back. |
| `CHANGE` | CHANGE a string to a numeric array and back. |
| `USING` | PRINT USING numeric and string examples. |
| `MODS` | Statement modifiers (IF / UNLESS / FOR). |
| `WHILE` | WHILE / NEXT loop. |
| `UNTIL` | UNTIL / NEXT loop. |
| `ERRDEMO` | ON ERROR GOTO / ERR / ERL. |
| `CPU` | PEEK / SYS demo of the 11/70 job and memory figures. |
| `MYCOPY` | Copy a file (prompts From-- / To--). |
| `PK` | OPEN PK: and drive a child login. |
| `MITM` | Character tap of KB0: through PK: (run at Bye). |
| `BUNNY` | DECUS bunny picture (PRINT # to KB: or LP:). Donini, RSTS-11-24. |
| `PICTUR` | DECUS name-plate picture. Donini, RSTS-11-24. |
| `BLKJK` | DECUS blackjack. Donini, RSTS-11-24. |
| `CUKALK` | DECUS chuck-a-luck. Donini, RSTS-11-24. |
| `THEORM` | DECUS Chinese remainder theorem. Donini, RSTS-11-24. |

Pascal (RUN *name* or RUN *name*.PAS):

| Program | What it does |
|---------|----------------|
| `HELLO` | Writes HELLO FROM PASCAL. |
| `FACT` | Prints 6 factorial (720). |
| `BAGELS` | Pico / Fermi / Bagels. |
| `HAMURA` | Hammurabi. |
| `HUNT` | Hunt the Wumpus. |
| `MAZE` | Small maze. |
| `CHOMP` | Chocolate-bar chomp. |
| `CRAPS` | Pass-line craps. |

`README.TXT` in the account is the short command list (password GUEST).

## `[1,9]` LIBRARY (`demos/`)

| Program | What it does |
|---------|----------------|
| `COMP` | Self-checking BASIC-PLUS exerciser. Prints `FAIL n` or ends `ALL PASSED`. Log in as LIBRARY and `RUN COMP`. |
| `DATA` | Virtual array: writes and reads 1000 records in `DATA.TMP`. |
| `WHOAMI` | Prints account, `SYS(CHR$(1))`, and the job number. Seeded compiled `<232>` as well, so a guest can `RUN [1,9]WHOAMI` with temporary privilege. |

## `[200,200]` DEMO

| Program | What it does |
|---------|----------------|
| `HELLO` | Points at OLD SIEVE. |
| `SIEVE` | Eratosthenes sieve up to 50. |

## `[1,2]` CUSPs (`cusps/`)

System programs, not toys. They parse the CCL command tail (`SYS 6,-18`) and call FIP.

| Program | What it does |
|---------|----------------|
| `PIP` | Copy, delete, rename, concatenate; `/LI` chains to DIRECT. |
| `DIRECT` | DIR / CAT. |
| `SYSTAT` | Jobs, disks, memory (`/D`, `/B`, `/R`, …). |
| `QUE` / `QUMRUN` | Print/batch queue. |
| `PLEASE` | Operator messages. |
| `BACKUP` | Backup dialogue. |
| `SUBMIT` | Submit to batch. |
| `QUOLST` | Quota list. |
| `UTILITY` | UTILITY functions. |
| `TTYSET` | Terminal SET. |
| `CCL` | Concise Command Language. |

## Other guest BASIC-PLUS

Everything else in `[100,100]` that compiled. Status is the smoke `RUN` above, not a played-through session.

| Program | Smoke | From the listing |
|---------|-------|------------------|
| `1CHECK` | stopped at INPUT (needs you) | SOLITAIRE CHECKER PUZZLE BY DAVID AHL |
| `23MTCH` | stopped at INPUT (needs you) | WRITTEN BY BOB ALBRECHR, PEOPLES COMPUTER CO |
| `3DPLOT` | error (Too many iterations) | — |
| `8080` | stopped at INPUT (needs you) | 8008 CROSS ASSEMBLER. WRITTEN BY R. TAPP, APRIL 1975. |
| `941REC` | needs a file or CHAIN target | PRINTS 941-A TAX RECONCILIATION |
| `ABUILD` | needs a file or CHAIN target | ABUILD RAINER VON SALESKI FEB 1975BUILDS THE FILE "ALPHA.BET" FOR PAPER TAPE LABELS |
| `ACEYDU` | stopped at INPUT (needs you) | GAME OF ACEY-DUCEY WRITTEN BY BILL PALMBY |
| `ACNODE` | stopped at INPUT (needs you) | GRAPHICAL OUTPUT (HP 7200A PLOTTER): (Y OR N) |
| `ADD` | needs a file or CHAIN target | PROGRAM NAME --> A D D -- BY BOB HUNTSMAN |
| `ADDFRA` | needs a file or CHAIN target | PROGRAM NAME --> A D D F R A -- BY BOB HUNTSMAN |
| `ADDRTS` | error (I/O error) | ADD & REMOVE RUN-TIME SYSTEM(S) |
| `ADLIST` | needs a file or CHAIN target | ADLIST - LIST STUDENT NAMES AND ADDRESSES |
| `ADVFRQ` | error (Undefined line number) | ADVFRQ -- ADVISOR FREQUENCY TALLY |
| `ADVLIS` | error (I/O error) | ADVLIS - PRINTS LIST OF STUDENTS,YR,ADVISORS |
| `ADVSD` | stopped at INPUT (needs you) | STANDARD ERROR OF THE MEAN IS |
| `AGEPO` | stopped at INPUT (needs you) | PRINTS AGE ANALYSIS OF PURCHASE ORDERS. |
| `ALUMX` | stopped at INPUT (needs you) | ALUMX -- COMPLETE LISTING FOR ALUMNI FILE ONLY! CLUBS ARE INCLUDED. CHOICE OF SEQ ACCESS FOR ID! ... |
| `AMAZIN` | stopped at INPUT (needs you) | ABLE PROGRAM BY JACK HAUBER, LOOMIS SCHOOL, WINDSOR, CT |
| `ANALAD` | ran to END | FREQ, GC |
| `ANALYS` | error (RETURN without GOSUB) | 500.28 STAT11 - ANALYSANALYSIS OF VARIANCE MODULE |
| `ANBOOK` | needs a file or CHAIN target | PROGRAM NAME -AN BOOK- BY BOB HUNTSMAN |
| `ANIMAL` | stopped at INPUT (needs you) | PLAY 'GUESS THE ANIMAL' WITH RSTS |
| `ANLCSB` | stopped at INPUT (needs you) | ANLCSB -- ANALYSIS OF RANK/CLASS AND SAT SCORES! FOR CURRENT STUDENTS |
| `ANNUIT` | stopped at INPUT (needs you) | ANNUIT*****BUSINESS PROGRAM |
| `ANVAR2` | error (Out of data) | ANVAR2 **** STATISTICS PROGRAM |
| `ANVAR3` | stopped at INPUT (needs you) | ANVAR3: ANALYSIS OF VARIANCE FOR TWO VARIABLES OF |
| `ANVAR4` | stopped at INPUT (needs you) | ANALYSIS OF VARIANCE FOR A TWO-WAY EXPERIMENT |
| `APREG` | needs a file or CHAIN target | PRINTS ACCOUNTS PAYABLE REGISTER |
| `APTRCP` | needs a file or CHAIN target | ARRANGE AND PRINT PAYROLL RECAP. |
| `ARGGLR` | needs a file or CHAIN target | ARRANGES GLR FILE! |
| `ARGLOC` | needs a file or CHAIN target | ARRANGES MST FOR LOCATION EXPENDITURE REPORT! |
| `ARGMST` | stopped at INPUT (needs you) | ARRANGES GENERAL LEDGER BALANCE FORWARD FILEBY A G.L. SORT! |
| `ARGPGM` | needs a file or CHAIN target | ARRANGES GENERAL LEDGERS GENERAL FUND BY PROGRAM, THEN CHAINS TO PRINTAN EXPENDITURE REPORT BY PR... |
| `ARGPRJ` | needs a file or CHAIN target | ARRANGES PAYROLL JOURNAL EXPENSE FILE! |
| `ARGPRO` | needs a file or CHAIN target | ARRANGES PAYROLL JOURNAL OBLIGATIONS FILE! |
| `ARGUER` | needs a file or CHAIN target | ARRANGES UER FILE! |
| `ASCIIU` | ran to END | "ASCIIU" IS PART OF THE "72PLOT" SUITE OF PROGRAMS AND GENERATESTHE VIRTUAL FILE "ASCII.VIR" USED... |
| `ASCPRO` | needs a file or CHAIN target | BUILDS P/R JOURNAL OBLIGATIONS FROM ASC'S OUTSTANDING BALANCES. |
| `ASGNMT` | stopped at INPUT (needs you) | ASGNMT ***** BUSINESS PROGRAM |
| `ATG5` | stopped at INPUT (needs you) | JOURNAL, LEDGER, TRIAL BALANCE |
| `ATG7` | stopped at INPUT (needs you) | TRANSACTION AND CLOSING JOURNALS.LEDGER,TRIAL BALANCE |
| `ATG8` | stopped at INPUT (needs you) | ATG8-- WORK SHEET WITH TRIAL BALANCE AND ADJUSTING ENTRIES PRINTED |
| `ATG9` | stopped at INPUT (needs you) | JOURNALS OF TRANSACTIONS,ADJUSTMENTS,CLOSING ENTRIES --LEDGER AND POST-CLOSING TRIAL-BALANCE |
| `ATHEXP` | stopped at INPUT (needs you) | PRINTS ATHLETIC EXPENDITURE REPORT. |
| `ATN` | stopped at INPUT (needs you) | REM ATN! |
| `AVERG1` | stopped at INPUT (needs you) | AVERG1: AVERAGES AND CURVES GRADES |
| `AXES` | ran to END | "AXES" IS CHAINED FROM "72PLOT".SEE DOCUMENTATION OF "72PLOT" FOR RUN IMPLEMENTATION. |
| `BAGLES` | stopped at INPUT (needs you) | BAGLES NUMBER GUESSING GAME |
| `BALSHT` | stopped at INPUT (needs you) | BALSHT*****BUSINESS PROGRAM |
| `BATADJ` | needs a file or CHAIN target | BATCH PAYROLL ADJUSTMENT FILE |
| `BATBUG` | needs a file or CHAIN target | BATCHES BUDGET MODIFICATIONS AND CREATES FILE. |
| `BATCB` | needs a file or CHAIN target | BATCHES CASH RECEIPTS OR BANK DEPOSITS AND CREATES OR ADDS TO FILES. |
| `BATGJ` | needs a file or CHAIN target | BATCHES GENERAL JOURNALS AND CREATES FILE! |
| `BATINP` | needs a file or CHAIN target | BATCHES INVOICES OR P.O. AND CREATES OR ADDS TO THEIR FILES! |
| `BATJV` | needs a file or CHAIN target | BATCHES JOURNAL VOUCHERS AND CREATES FILE! |
| `BATPKC` | needs a file or CHAIN target | BATCHES PINK CHECKS AND CREATES FILE! |
| `BATPLT` | needs a file or CHAIN target | BUILD PAYROLL PRELIST FILE |
| `BATTCD` | error (I/O error) | BUILD TIME CARD FILE |
| `BATYEL` | needs a file or CHAIN target | BATCHES YELLOW INVOICES AND CREATES FILE! |
| `BDAMRT` | stopped at INPUT (needs you) | BOND AMORTIZATION! WRITTEN BY DARRYL JOHNSON AND RICHARD D'ANGELO! BENTLEY COLLEGE FEB '73 |
| `BDAVAL` | stopped at INPUT (needs you) | THIS PROGRAM WRITTEN BY ELBERT B GREYNOLDS!REVISED AND MODIFIED BY DARRYL JOHNSON AND RICHARD D'A... |
| `BEMDES` | stopped at INPUT (needs you) | BEMDES **** ENGINEERING PROGRAM |
| `BESSEL` | error (Too many iterations) | REVISED APRIL ,1972 ANDY ROTH C.C.G. |
| `BINOPO` | stopped at INPUT (needs you) | REVISED APRIL, 1972 BY ED BAKER |
| `BISQAR` | stopped at INPUT (needs you) | BISQAR: SQUARING BINOMIALS |
| `BLK3X5` | needs a file or CHAIN target | PRINT 3X5 CARDS FOR PAYROLL |
| `BLKJAC` | stopped at INPUT (needs you) | DO YOU WANT INSTRUCTIONS (IF SO TYPE A 1) |
| `BLLIST` | stopped at INPUT (needs you) | PRINTS BILL LIST TWICE |
| `BNDPRC` | stopped at INPUT (needs you) | BNDPRC ***** BUSINESS PROGRAM |
| `BNDYLD` | stopped at INPUT (needs you) | BNDYLD*****BUSINESS PROGRAM |
| `BNKRSV` | stopped at INPUT (needs you) | BNKRSV*****BUSINESS PROGRAM |
| `BOMBER` | stopped at INPUT (needs you) | SHOULD BE EASY.YOU'RE FLYING A NAZI-MADE PLANE. |
| `BOUNCE` | stopped at INPUT (needs you) | THIS SIMULATION LETS YOU SPECIFY THE INITIAL VELOCITY |
| `BOWL` | stopped at INPUT (needs you) | AND ORIGINAL IDEA AND PROGRAMED BY PAUL PERAINO |
| `BOX` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `BOXA` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `BOXING` | stopped at INPUT (needs you) | PROGRAM SUBMITTED BY JESSE LYNCH, ST.PAUL, MN. |
| `BOXM` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `BRDED` | needs a file or CHAIN target | BATCH REGULAR DEDUCTION CARDS |
| `BRDEXP` | stopped at INPUT (needs you) | PRINTS BOARD EXPENDITURE REPORT |
| `BSDED` | needs a file or CHAIN target | BATCH SUPPLEMENTRY PAYROLL DEDUCTION CARDS |
| `BUDGET` | stopped at INPUT (needs you) | BUDGET******BUSINESS PROGRAM |
| `BUG` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `BUILAM` | needs a file or CHAIN target | BUILAM- BUILD AND UPDATE THE ADVISR FILE |
| `BUILDC` | needs a file or CHAIN target | BUILDC- BUILD CLASS FILES FOR THE BULLETIN & ENROLLMENT |
| `BULEYE` | stopped at INPUT (needs you) | BULLSEYE BY DAVE AHL |
| `BULIST` | needs a file or CHAIN target | BULIST -LIST FILE INFORMATION TO BE USED |
| `BULL` | needs a file or CHAIN target | BULL- ADD CLASSES TO CLASS FILE |
| `BULLET` | needs a file or CHAIN target | BULLET- PRINT BULLETIN MASTER |
| `BUZZWD` | stopped at INPUT (needs you) | THIS COMPUTER DEMONSTRATION IS A NEW AID FOR |
| `BYIELD` | stopped at INPUT (needs you) | THIS PROGRAM WRITTEN BY ELBERT C GREYNOLDS!REVISED AND MODIFIED BY DARRYL JOHNSON AND RICHARD D'A... |
| `CADA` | error (I/O error) | ROUTINE WHICH SETS UP RESTART FILE |
| `CAIADD` | stopped at INPUT (needs you) | DRILL AND PRACTICE IN ADDITION |
| `CALC` | stopped at INPUT (needs you) | CALCULATOR PROGRAM RICK SATTERTHWAITE |
| `CALC2` | stopped at INPUT (needs you) | CALCULATOR PROGRAM RICK SATTERTHWAITE |
| `CALEN2` | ran to END | NOW ENTER EACH LINE, OF UP TO 8 CHARACTERS LONG (COUNTING BLANKS) |
| `CANO` | needs a file or CHAIN target | PROGRAM CANO, VERSION 1A (31-AUG-73)! |
| `CAPINV` | stopped at INPUT (needs you) | CAPINV*****BUSINESS PROGRAM |
| `CARDS` | error (Undefined line number) | CARDS -- PRINTS ADMISSIONS FILE! IN 3 X 5 CARD FORMAT |
| `CAS` | stopped at INPUT (needs you) | Program CAS.BAS Version 1 June, 1976This is the main driver program for CASANOVA |
| `CASE1` | needs a file or CHAIN target | ORIGINAL SOURCE: ACCOUNTING WITH THE COMPUTERBY: J.W. WILKINSONCOPYRIGHT: 1972 RICHARD D. IRWIN |
| `CASE2` | needs a file or CHAIN target | ORIGINAL SOURCE: J.W. WILKINSON ACCOUNTING WITH THE COMPUTERRICHARD D. IRWINTHIS VERSION BY: DARR... |
| `CASFIL` | needs a file or CHAIN target | CASFIL.BAS - THIS PROGRAM CREATES A SERIES OF VIRTUAL COREARRAYS IN THE FILE $CASE1.DAT FOR USE W... |
| `CASTST` | needs a file or CHAIN target | CASTST.BAS - TESTS PROGRAM FOR WILKINSON ACCOUNTING SET*<THIS PROGRAM CONTAINS THE CORRECT ENTRIE... |
| `CDETER` | ran to END | CDETER **** MATHERMATICS PROGRAM |
| `CEMGEN` | error (Too many iterations) | CEMGEN PROGRAM TO GENERATE INDIVIDUALIZED CHEMISTRY !! TEST QUESTIONS. PROGRAM ALSO PROVIDES ANSW... |
| `CEXPLN` | error (I/O error) | CEXPLN CEXPLN CEXPLN CEXPLN CEXPLN CEXPLN |
| `CHANGI` | needs a file or CHAIN target | CHANGI- CHANGE AN INCOMPLETE INTO A RECORDED GRADE |
| `CHASH` | needs a file or CHAIN target | CHASH -CHANGE HASH NUMBERS |
| `CHEKER` | stopped at INPUT (needs you) | CHECKERS INITALIZATION PROGRAM |
| `CHI0SQ` | error (RETURN without GOSUB) | 500.19 - STAT11 - CHI0SQCHI SQUARE MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BYDEC ENGIN... |
| `CHIEF` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `CHISQ` | stopped at INPUT (needs you) | REVISED APRIL, 1972 BY ED BAKER |
| `CHISQS` | stopped at INPUT (needs you) | ENTER YOUR POINTS IN DATA STATEMENTS STARTING |
| `CHOMP` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `CLASST` | ran to END | EXAMPL -- EXAMPLE OF RECORD I/O PROGRAM! USING THE STANDARD ATRIBUTES SUBROUTINE. |
| `CLCNTC` | stopped at INPUT (needs you) | CLCNTC -- CLASS COUNT FOR NEW CURRICULUM |
| `CLDIST` | error (I/O error) | CLDIST -- DISTRIBUTION OF CLASS SIZES |
| `CLEAN` | ran to END | PROGRAM TO SEND 'CLEAN' MESSAGE TO ALL THE TERMINALS! BY CHARLIE GEHMAN! NMH SUMMER SCHOOL, 4-JUL... |
| `CLEARU` | needs a file or CHAIN target | CLEARU- INITIALIZE THE MAILER & SWITCH FILES |
| `CLFREQ` | needs a file or CHAIN target | CLFREQ -- TIME SLOT OCCUPATION FREQUENCIES! FOR CLASSES. TWO FILES ARE REQUIRED: |
| `CLIST` | needs a file or CHAIN target | CLIST -CLASS LIST PROGRAM |
| `CLSTFR` | error (Too many iterations) | CLSTFR -- TRANSFERS TO AN OUTPUT FILE! THE RECORDS OF STUDENTS IN A PARTICULAR CLASS. |
| `CMOD1` | error (I/O error) | CMOD1 CMOD1 CMOD1 CMOD1 CMOD1 CMOD1 |
| `CMOD2` | error (I/O error) | CMOD2 CMOD2 CMOD2 CMOD2 CMOD2 CMOD2 CMOD2 |
| `CMOD3` | error (I/O error) | CMOD3 CMOD3 CMOD3 CMOD3 CMOD3 CMOD3 |
| `CMOD4` | error (I/O error) | CMOD4 CMOD4 CMOD4 CMOD4 CMOD4 CMOD4 |
| `CMOD5` | error (I/O error) | CMOD5 CMOD5 CMOD5 CMOD5 CMOD5 CMOD5 CMOD5 |
| `CMOD6` | error (Subscript out of range) | CMOD6 CMOD6 CMOD6 CMOD6 CMOD6 CMOD6 |
| `CMOD7` | error (I/O error) | CMOD7 CMOD7 CMOD7 CMOD7 CMOD7 CMOD7 |
| `CMOD8` | error (I/O error) | CMOD8 CMOD8 CMOD8 CMOD8 CMOD8 CMOD8 |
| `CMODA` | error (I/O error) | CMODA CMODA CMODA CMODA CMODA CMODA |
| `CMODB` | error (I/O error) | CMODB CMODB CMODB CMODB CMODB CMODB CMODB |
| `CMODD` | error (I/O error) | CMODD CMODD CMODD CMODD CMODD CMODD |
| `CMODE` | error (I/O error) | NORMAL DISTRIBUTION |
| `CMODF` | error (I/O error) | BEHRENS FISHER DISTRIBUTION |
| `CMODH` | error (I/O error) | POSTERIOR MULTINOMIAL |
| `CMODK` | error (I/O error) | IF YOU WANT A LIST OF THE GAMBLES TYPE '1' ELSE '0'. |
| `CMODL` | error (I/O error) | CMODL CMODL CMODL CMODL CMODL CMODL CMODL |
| `CMODM` | error (I/O error) | ENTRY OF BIVARIATE DATA |
| `CMODN` | error (I/O error) | INVERSE CHI-SQUARE DISTRIBUTION |
| `CMODO` | error (I/O error) | CMODO CMODO CMODO CMODO CMODO CMODO |
| `CMODP` | error (I/O error) | CMODP CMODP CMODP CMODP CMODP CMODP |
| `CMODQ` | error (I/O error) | NINE-POINT UNIVARIATE UTILITY-LEAST SQUARES FIT |
| `CMODR` | error (I/O error) | FITTING NORMAL OGIVE FUNCTION |
| `CMODS` | error (I/O error) | EXPECTED UTILITY USING NORMAL OGIVE UTILITY FUNCTION |
| `CMODT` | error (I/O error) | CMODT CMODT CMODT CMODT CMDOT CMODT |
| `CMODU` | error (I/O error) | CMODU CMODU CMODU CMODU CMODU CMODU |
| `CMONTR` | error (I/O error) | CMONTR CMONTR CMONTR CMONTR CMONTR |
| `COLUMS` | ran to END | "COLUMS" IS CHAINED FROM "72PLOT" VIA "AXES" AND "LABELS".SEE DOCUMENTATION OF "72PLOT" FOR RUN-I... |
| `COMPAC` | error (I/O error) | COMPAC -- SUBJECT CODE COMPACTING ROUTINE! FOR USE WITH CLI FILES. AFTER USE SUBJECT FILE! MUST B... |
| `CONVRT` | stopped at INPUT (needs you) | CONVRT V01A-01 |
| `COPIES` | stopped at INPUT (needs you) | COPIES -- PRODUCES MULTIPLE COPIES OF A! SEQUENTIAL FILE ON SPECIFIED OUTPUT DEVICE;! OPTIONAL FO... |
| `CORE` | needs a file or CHAIN target | PROGRAM CORE, VERSION 1A (31-AUG-73)! |
| `CORMAT` | ran to END | CORMAT ***** STATISTICS PROGRAM |
| `CORR` | needs a file or CHAIN target | PROGRAM CORR, VERSION 1A (31-AUG-73)! |
| `CORREL` | error (RETURN without GOSUB) | 500.21 - STAT11 - CORRELCORRELATION MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY THE DEC... |
| `COS` | stopped at INPUT (needs you) | REM COS! |
| `COSAP` | needs a file or CHAIN target | PROGRAM COSAP, VERSION 1A (31-AUG-73) |
| `COSH` | stopped at INPUT (needs you) | REM COSH! |
| `COUNT` | needs a file or CHAIN target | PROGRAM NAME --> C O U N T -- BY BOB HUNTSMAN |
| `COUNT2` | stopped at INPUT (needs you) | CLCNTC -- CLASS COUNT FOR NEW CURRICULUM |
| `CPATH` | stopped at INPUT (needs you) | SUBMITTED BY DSAA |
| `CRAPS` | stopped at INPUT (needs you) | CRAP GAME |
| `CREATE` | needs a file or CHAIN target | — |
| `CROSS0` | error (RETURN without GOSUB) | 500.23 - STAT11 - CROSS0CROSS-TABULATION MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY TH... |
| `CROUT1` | stopped at INPUT (needs you) | CROUT1 ***** MATHEMATICS PROGRAM |
| `CSBOUT` | stopped at INPUT (needs you) | CSBOUT -- PRINTS NAME & HOME CITY/STATE FOR CS |
| `CSHFLO` | stopped at INPUT (needs you) | CASH FLOW ANAYLSIS |
| `CSPCVT` | error (I/O error) | PROGRAM CSPCVT, VERSION 1A (31-AUG-73)! |
| `CSPDEM` | needs a file or CHAIN target | PROGRAM CSPDEM, VERSION 1A (31-AUG-73)! |
| `CUBE` | stopped at INPUT (needs you) | PROGRAM NAME -CUBE- BY BOB HUNTSMAN |
| `CUMAV` | stopped at INPUT (needs you) | CUMAV -- SEM CUM AND CUM AVERAGES FOR:! RESIDENCES, ALL COLLEGE, AND CLASS YEARS |
| `CURSOR` | ran to END | CURSORTHIS FILE LISTS SOME OF THE CURSOR FUNCTIONS/GOSUBS WHICHWORK WITH THE ADDS-580 AND ADDS 52... |
| `CXCOS` | stopped at INPUT (needs you) | REM COMPLEX COS! |
| `CXCOSH` | stopped at INPUT (needs you) | REM COMPLEX COSH! |
| `CXEXP1` | stopped at INPUT (needs you) | COMPLEX EXP!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVESITY! ON PDP 11/45! VERSION ... |
| `CXLOG` | stopped at INPUT (needs you) | COMPLEX LOG!! KEYED IN BY TIMOTHY SHANE MCCOY ! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSIO... |
| `CXSIN` | stopped at INPUT (needs you) | COMPLEX SIN!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY ! ON PDP 11/45! VERSIO... |
| `CXSINH` | stopped at INPUT (needs you) | COMPLEX SINH!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY ! ON PDP 11/45! VERSI... |
| `CYEARS` | error (Too many iterations) | CYEARS - ALLOWS INPUT OF SELECTED CLASS YEARS! FOR USE WITH 'LABELX'. A FILE 'CYFIL.TMP'! IS CREA... |
| `D9899` | needs a file or CHAIN target | DELETE DEDUCTIONS 98 AND 99 AFTER PAYROLL |
| `DATA` | stopped at INPUT (needs you) | "72DATA" IS ONE OF THE "72PLOT" SUITE OF PROGRAMS.SEE DOCUMENTATION OF "72PLOT" FOR RUN IMPLEMENT... |
| `DATEIN` | stopped at INPUT (needs you) | THIS PROGRAMS BUILDS THE FILES TO USE IN THE DATING PROGRAM |
| `DBCONV` | stopped at INPUT (needs you) | PROGRAM DBCONV -- DARTMOUTH TO RSTS CONVERSION! WRITTEN BY ROBERT P. CARROL XAVIER UNIVERSITY COM... |
| `DE1OR` | stopped at INPUT (needs you) | DE-1OR ***** MATHEMATICS PROGRAM |
| `DE2OR` | stopped at INPUT (needs you) | DE2OR ***** MATHEMATICS PROGRAM |
| `DEBYE` | stopped at INPUT (needs you) | HAVE YOU ENTERED YOUR DATA |
| `DECSN` | stopped at INPUT (needs you) | DECSN**TOP MANAGEMENT GAME |
| `DEFUSE` | stopped at INPUT (needs you) | WRITTEN BY TOM KARZES, CURTIS JR HS, SUDBURY, MA |
| `DEPRE` | stopped at INPUT (needs you) | DEPRECIATION SIX METHODS! THIS PROGRAM WRITTEN BY! RICHARD D'ANGELO & DARRYL JOHNSON! BENTLEY COL... |
| `DERIV` | stopped at INPUT (needs you) | REVISED APRIL, 1972 ANDY ROTH C.C.G. |
| `DESTRY` | stopped at INPUT (needs you) | DESTRY.BAS !! |
| `DEVICE` | ran to END | DEVICE VER 6A EDIT 02 29-DEC-75 J.KRUPP |
| `DFQSD1` | needs a file or CHAIN target | PROGRAM DFQSD1, VERSION 1A (31-AUG-73)! |
| `DIAMND` | stopped at INPUT (needs you) | WRITTEN BY DAVID AHL, DIGITAL |
| `DIGIT` | stopped at INPUT (needs you) | DIGITS GAME FROM DARTMOUTH LIBRARY MODIFIED FORBASIC-PLUS BY DAVE AHL, DIGITAL PDP-11/45 GROUP |
| `DISC` | needs a file or CHAIN target | PROGRAM DISC, VERSION 1A (31-AUG-73)! |
| `DLTEMP` | needs a file or CHAIN target | DELETES EMPLOYEES FROM PAYROLL DISK! |
| `DLTVBK` | needs a file or CHAIN target | DELETES VENDORS FROM VENDOR BOOK! |
| `DRINKS` | stopped at INPUT (needs you) | THIS PROGRAM PREPARES DRINK RECIPES GUARANTEED TO MAKE YOUR NEXT |
| `DROIPB` | stopped at INPUT (needs you) | DISCOUNTED RETURN ON INV |
| `DROP` | needs a file or CHAIN target | DROP- DROPS STUDENTS FROM CLASSES |
| `DTBACK` | stopped at INPUT (needs you) | DTBACK -- WILL COPY A LARGE MASTER FILE ONTO SEVERAL! DECTAPES. ANY PORTION OF THE FILE (IN 530 B... |
| `DUMP` | stopped at INPUT (needs you) | OUTPUT FILE DUMP PROGRAM |
| `DYNPRO` | stopped at INPUT (needs you) | DYNPRO ***** BUSINESS PROGRAM |
| `EDIT8` | needs a file or CHAIN target | EDIT8 CLARK BAKER 2/72 C.O.G. |
| `EDITA` | needs a file or CHAIN target | EDITA -- ATTRIBUTES FILE EDITOR! FILE DESCRIPTIONS IN '$ATRIB' MAY BE EDITED IN PLACE;! IF NEW TY... |
| `EDITR1` | ran to END | DOCUMENTATION PROGRAM FOR "EDITER.BAS" |
| `ELEMEN` | error (RETURN without GOSUB) | 500.16 - STAT11 - ELEMENELEMENTARY STATISTICS MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY ... |
| `EMPTSA` | needs a file or CHAIN target | PRINTS EMPLOYEES TSA DEDUCTIONS |
| `ENROLL` | ran to END | ENROLL -VERSION 2B |
| `EPHEM1` | needs a file or CHAIN target | EPHEM1 |
| `EPHEM2` | needs a file or CHAIN target | EPHEM2 |
| `EQUITY` | stopped at INPUT (needs you) | EQUITY ***** BUSINESS PROGRAM |
| `ESTA` | needs a file or CHAIN target | PROGRAM ESTA, VERSION 1A (31-AUG-73)! |
| `EVEN` | stopped at INPUT (needs you) | GAME OF EVEN WINS -- CYBERNETIC VERSION |
| `EXAMPL` | stopped at INPUT (needs you) | EXAMPL -- EXAMPLE OF RECORD I/O PROGRAM! USING THE STANDARD ATRIBUTES SUBROUTINE. |
| `EXDRSK` | stopped at INPUT (needs you) | EXDRSK*****BUSINESS PROGRAM |
| `EXP` | stopped at INPUT (needs you) | EXP!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION RSTS/E ... |
| `EXP001` | needs a file or CHAIN target | PROGRAM NAME: "EXP001" |
| `EXP003` | needs a file or CHAIN target | PROGRAM NAME* "EXP003"PRODUCES A VOUCHER LISTING |
| `EXP011` | needs a file or CHAIN target | PROGRAM NAME:"EXP011" |
| `EXP015` | needs a file or CHAIN target | PROGRAM NAME: "EXP015" |
| `EXP016` | needs a file or CHAIN target | PROGRAM NAME: "EXP016" |
| `EXP021` | needs a file or CHAIN target | PROGRAM NAME:"EXP021" |
| `EXP022` | needs a file or CHAIN target | PROGRAM NAME:"EXP022" |
| `EXP023` | needs a file or CHAIN target | PROGRAM NAME:"EXP023" |
| `EXP025` | needs a file or CHAIN target | PROGRAM NAME: "EXP025" |
| `EXP030` | needs a file or CHAIN target | PROGRAM NAME:"EXP030" |
| `EXP031` | needs a file or CHAIN target | PROGRAM NAME: EXP031 |
| `EXP040` | needs a file or CHAIN target | PROGRAM NAME:"EXP040" |
| `EXP043` | needs a file or CHAIN target | PROGRAM NAME"EXP043" |
| `EXP047` | needs a file or CHAIN target | PROGRAM NAME:"EXP047" |
| `EXP048` | needs a file or CHAIN target | PROGRAM NAME: "EXP048" |
| `EXP049` | needs a file or CHAIN target | PROGRAM NAME:"EXP049" |
| `EXP050` | needs a file or CHAIN target | PROGRAM NAME: "EXP050" |
| `EXP051` | needs a file or CHAIN target | PROGRAM NAME:"EXP051" |
| `EXP060` | needs a file or CHAIN target | PROGRAM NAME:"EXP060" |
| `EXP071` | needs a file or CHAIN target | PROGRAM NAME "RET002" |
| `EXP072` | needs a file or CHAIN target | PROGRAM NAME "RET003" |
| `EXP074` | needs a file or CHAIN target | PROGRAM NAME "RET005" |
| `EXP080` | needs a file or CHAIN target | PROGRAM NAME: EXP080 |
| `EXP084` | stopped at INPUT (needs you) | PROGRAM NAME:"EXP084" |
| `EXP086` | stopped at INPUT (needs you) | PROGRAM NAME:"EXP086" |
| `EXP088` | stopped at INPUT (needs you) | PROGRAM NAME:"EXP088" |
| `EXP095` | needs a file or CHAIN target | PROGRAM NAME:"EXP095" |
| `EXP148` | needs a file or CHAIN target | PROGRAM NAME"EXP148" |
| `EXP245` | needs a file or CHAIN target | : PROGRAM NAME "EXP245" |
| `EXP276` | needs a file or CHAIN target | PROGRAM NAME"EXP276" |
| `EXP40E` | needs a file or CHAIN target | PROGRAM NAME "EXP40E" |
| `EXPX44` | needs a file or CHAIN target | PROGRAM NAME- EXPX44 |
| `EXPX46` | needs a file or CHAIN target | PROGRAM NAME: "EXPX46" |
| `EXPX85` | stopped at INPUT (needs you) | PROGRAM NAME: "EXPX85" BANK RECONCILIATION |
| `EXSMOO` | stopped at INPUT (needs you) | EXSMOO*****BUSINESS PROGRAM |
| `FACTOR` | stopped at INPUT (needs you) | REVISED APRIL,1972 ANDY ROTH C.C.G. |
| `FACTRL` | stopped at INPUT (needs you) | FACTRL: FACTORIAL PROGRAM, TRANSLATED BY PROJECT DELTA |
| `FATHER` | stopped at INPUT (needs you) | WANT TO HAVE A DEBATE WITH YOUR FATHER, EH? |
| `FILSUB` | ran to END | THE FILE '$ATRIB' HAS BEEN DELETED; |
| `FINAL` | needs a file or CHAIN target | PROGRAM NAME --> F I N A L -- BY BOB HUNTSMAN |
| `FIXIPG` | stopped at INPUT (needs you) | FIXES INVOICES, G.J., OR P.O.! |
| `FIXTAP` | stopped at INPUT (needs you) | FIXES TIME CARDS, ADJUSTMENTS, PRELISTS |
| `FLASHA` | needs a file or CHAIN target | PROGRAM NAME --> F L A S H A -- BY BOB HUNTSMAN |
| `FLASHM` | needs a file or CHAIN target | PROGRAM NAME --> F L A S H M -- BY BOB HUNTSMAN |
| `FLASHS` | needs a file or CHAIN target | PROGRAM NAME --> F L A S H S -- BY BOB HUNTSMAN |
| `FLOPPY` | stopped at INPUT (needs you) | FLOPPY DISK UTILITY (RT11 COMPATABLE) |
| `FLPFOP` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `FLPHLP` | needs a file or CHAIN target | PROGRAM TO PUT OUT TEXT FILES TO TERMINALS |
| `FN3` | error (Undefined function) | — |
| `FN4` | error (Undefined function) | — |
| `FN5` | error (Undefined function) | — |
| `FN6` | error (Undefined function) | — |
| `FN7` | error (Undefined function) | — |
| `FN8` | error (Undefined function) | — |
| `FNA1` | error (Undefined function) | — |
| `FNA2` | error (Undefined function) | — |
| `FNAA` | error (I/O error) | — |
| `FNB` | error (Undefined function) | — |
| `FNC` | error (Undefined function) | — |
| `FNCTS` | error (Too many iterations) | REVISED MARCH 1972 ANDY ROTH C.C.G. |
| `FND1` | error (Undefined function) | — |
| `FND2` | error (Undefined function) | — |
| `FNE1` | error (Undefined function) | — |
| `FNI1` | error (Undefined function) | — |
| `FNP` | error (Undefined function) | — |
| `FNP2` | error (Undefined function) | — |
| `FNS0` | error (Undefined function) | — |
| `FNT1` | error (Undefined function) | — |
| `FNT2` | error (Undefined function) | — |
| `FOOTBL` | stopped at INPUT (needs you) | THIS IS A DEMONSTRATION OF PDP-11 BASIC |
| `FOTBAL` | stopped at INPUT (needs you) | PROGRAM WRITTEN BY RAYMOND W. MISEYKA |
| `FQEQ` | needs a file or CHAIN target | PROGRAM FQEQ, VERSION 1A (31-AUG-73)! |
| `FQRT` | needs a file or CHAIN target | PROGRAM FQRT, VERSION 1A (31-AUG-73)! |
| `FRACAD` | needs a file or CHAIN target | PROGRAM NAME --> F R A C A D -- BY BOB HUNTSMAN |
| `FREQ` | needs a file or CHAIN target | FREQ: FREQUENCY BETWEEN BOUNDARIES |
| `FRQAPP` | ran to END | FREQUENCY ANALYSIS PACKAGEDEVELOPED AT: CENTRAL STATE UNIVERSITYCOMPUTER CENTEREDMOND, OKLAHOMA 7... |
| `FTCH02` | needs a file or CHAIN target | FTCH02 -- FETCH OVERLAY #2! SORTS ADDITIONS AND COPIES THEM TO A! TEMPORARY FILE FOR MERGE PHASE. |
| `FURS` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `GABLE` | needs a file or CHAIN target | GABLE- GRADE LABEL PROGRAM |
| `GAME` | stopped at INPUT (needs you) | GAME.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `GAMES` | error (I/O error) | GAMES VER 6B EDIT 00 01-MAR-77 J.CONDICTWRITTEN BY JIM CONDICT '78, MIDDLEBURY COLLEGE, VERMONT. |
| `GANOVA` | stopped at INPUT (needs you) | GANOVA: ANALYSIS OF VARIANCE (2-WAY) |
| `GCF` | needs a file or CHAIN target | PROGRAM NAME --> G C F -- BY BOB HUNTSMAN |
| `GCOLL4` | error (I/O error) | GCOLL4 V3 |
| `GCPATH` | stopped at INPUT (needs you) | STANFORD UNIVERSITY GRADUATE SCHOOL OF BUSINESS |
| `GCPM1` | stopped at INPUT (needs you) | GCMP1: CRITICAL PATH ANALYSIS |
| `GEN1` | stopped at INPUT (needs you) | Program GEN1.BAS Version 1 June, 1976This is the data generator for Unit 1( Calculating the Varia... |
| `GEN2A` | stopped at INPUT (needs you) | Program GEN2A.BAS Version 1 June, 1976This is the data generator for Unit 2A: One-way ANOVA, Resp... |
| `GEN2B` | stopped at INPUT (needs you) | Program GEN2B.BAS Version 1 June, 1976This is the data generator for Unit 2B: One-way ANOVA, Conc... |
| `GEN3A` | stopped at INPUT (needs you) | Program GEN3A.BAS Version 1 June, 1976This is the data generator for Unit 3A: Two-way ANOVA, Attr... |
| `GEN3B` | stopped at INPUT (needs you) | Program GEN3B.BAS Version 1 June, 1976This is the data generator for Unit 3B: Two-way ANOVA, Anti... |
| `GEN4A` | stopped at INPUT (needs you) | Program GEN4A.BAS Version 1 June, 1976This is the data generator for Unit 4A: Three-way ANOVA, Ag... |
| `GEN4B` | stopped at INPUT (needs you) | Program GEN4B.BAS Version 1 June, 1976This is the data generator for Unit 4B: Three-way ANOVA, Re... |
| `GEN5A` | stopped at INPUT (needs you) | Program GEN5A.BAS Version 1 June, 1976This is the data generator for Unit 5A: Repeated Measures, ... |
| `GEN5B` | stopped at INPUT (needs you) | Program GEN5B.BAS Version 1 June, 1976This is the data generator for Unit 5B: Repeated Measures, ... |
| `GEN6A` | stopped at INPUT (needs you) | Program GEN6A.BAS Version 1 June, 1976This is the data generator for Unit 6A: Mixed Within & Betw... |
| `GEN6B` | stopped at INPUT (needs you) | Program GEN6B.BAS Version 1 June, 1976This is the data generator for Unit 6B: Mixed Within & Betw... |
| `GEN7A` | stopped at INPUT (needs you) | Program GEN7A.BAS Version 1 June, 1976This is the data generator for Unit 7A: Hierarchical Groups... |
| `GEN8A` | stopped at INPUT (needs you) | Program GEN8A.BAS Version 1 June, 1976This is the data generator for Unit 8A: Analysis of Covaria... |
| `GEN9A` | stopped at INPUT (needs you) | Program GEN9A.BAS Version 1 June, 1976This is the data generator for Unit 9A: Latin Square, Solut... |
| `GENER` | error (Out of data) | GENER- GENERATES THE SOLVE SYSTEM FOR SPECIFIC FILE |
| `GENES` | stopped at INPUT (needs you) | WRITTEN BY JEFFREY ROBBINS! CLASS OF '76 NORTHFIELD MT. HERMON!! KEYED IN BY TIMOTHY SHANE MCCOY ... |
| `GEOGRA` | stopped at INPUT (needs you) | GEOGRA -- GEOGRAPHICAL ANALYSIS OF CURRENT STUDENTS |
| `GEOMEN` | stopped at INPUT (needs you) | REVISED ANDY ROTH C.C.G. JUNE ,1972 |
| `GFFT` | ran to END | INSERT VALUE OF "G" HERE |
| `GINTLP` | stopped at INPUT (needs you) | GINTLP: LINEAR PROGRAMMING -- VARIABLES RESTRICTED TO VALUES |
| `GIRRPV` | stopped at INPUT (needs you) | GIRRPV: INVESTMENT RETURN (CASH FLOW) |
| `GKASSF` | stopped at INPUT (needs you) | $GKASSF |
| `GMRGB` | stopped at INPUT (needs you) | GMRGB: SECURITIES PORTFOLIO ANALYSIS AND DETERMINATION |
| `GNMRVB` | stopped at INPUT (needs you) | GNMRVB: SECURITIES PORTFOLIO ANALYSIS AND DETERMINATION |
| `GNPSUM` | stopped at INPUT (needs you) | GNPSUM ***** BUSINESS PROGRAM |
| `GOMOKO` | stopped at INPUT (needs you) | THAT YOU SPECIFY. DURING YOUR PLAY, YOU MAY COVER ONE GRID |
| `GPALIS` | ran to END | GPALIS - LISTING OF CUMULATIVE AVERAGES! AND HOURS PASSED, ETC. 4 & 9 POINT. |
| `GPALS2` | ran to END | GPALIS - LISTING OF CUMULATIVE AVERAGES! AND HOURS PASSED, ETC. 4 & 9 POINT. |
| `GPALS3` | ran to END | GPALS3 -- LISTING OF RANK, SEM AVE, OR CUM AVE! ON EITHER 4 OR 9 POINT SCALE |
| `GRAD49` | stopped at INPUT (needs you) | GRAD49 -- SEMESTER GRADE REPORT:! BOTH 4 AND 9 POINT SYSTEMS.! SIX FILES ARE REQUIRED |
| `GRADE` | stopped at INPUT (needs you) | GRADE - COPYRIGHT 1971, POLYTECHNIC INSTITUTE OF BROOKLYN |
| `GRADEB` | needs a file or CHAIN target | GRADEB- BUILD GRADE RECORDING FILE |
| `GRADER` | needs a file or CHAIN target | GRADER - GRADE RECORDING PROGRAM |
| `GRADES` | stopped at INPUT (needs you) | SCHEDU -- STUDENT CLASS SCHEDULES! USING COURSE CREDITS. |
| `GRADST` | needs a file or CHAIN target | GRADST- STATUS REPORT ON GRADE RECORDING |
| `GRADZE` | stopped at INPUT (needs you) | G R A D Z E |
| `GRAPH` | error (I/O error) | RSTS/E SYSTEM PERFORMANCE MEASUREMENT - V5B-24! WRITTEN BY:I.F. (BUD) DAWSONMACMILLAN BLOEDEL LTD... |
| `GRDC49` | stopped at INPUT (needs you) | GRDC49 -- CREATE NEW CUM GPA FILE! FROM SEMESTER GRADES. |
| `GRDL49` | stopped at INPUT (needs you) | GRDL49 -- SEMESTER GRADE REPORT IN FORMAT! OF TRANSCRIPT UPDATE LABELS; BOTH 4 & 9 POINT! SYSTEMS... |
| `GRDSP2` | stopped at INPUT (needs you) | GRDSP2 -- GRADE SPECTRUM TOTALS:! USE CLASS LIST FILE |
| `GRDSPC` | stopped at INPUT (needs you) | GRDSPC -- GRADE SPECTRUM ANALYSIS! REQUIRES CLASS LIST AND SUBJECT FILES |
| `GRGPLT` | needs a file or CHAIN target | GRGPLT: SIMPLE REGRESSION AND PLOT |
| `GRISKA` | stopped at INPUT (needs you) | STANFORD GRADUATE SCHOOL OF BUSINESS |
| `GSIMEQ` | stopped at INPUT (needs you) | GSIMEQ:SIMULTANEOUS LINEAR EQUATIONS |
| `GSSS` | needs a file or CHAIN target | GSSS: SMALL SYSTEMS SIMULATOR |
| `GSTKVL` | stopped at INPUT (needs you) | GSTKVL: STOCK VALUATION |
| `GTHOR` | stopped at INPUT (needs you) | GTHOR: SECURITIES ESP GROWTH |
| `GUNER1` | stopped at INPUT (needs you) | 'WAR 3'. ORIGINAL 8K MODV FOCAL BY MIKE FURMAN |
| `GUNNER` | stopped at INPUT (needs you) | MODIFIED AND CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `GVOTE` | stopped at INPUT (needs you) | GVOTE: COMMITTEE CHOICE ANALYSIS |
| `HANG` | stopped at INPUT (needs you) | GAME OF HANGMAN BY DAVE AHL, DIGITAL |
| `HASHB` | needs a file or CHAIN target | HASHB- BULID HASH FILE |
| `HDUMP` | error (Out of data) | EXAMPL -- EXAMPLE OF RECORD I/O PROGRAM! USING THE STANDARD ATRIBUTES SUBROUTINE. |
| `HELPLG` | stopped at INPUT (needs you) | Program HELPLG.BAS Version 1 June, 1976This is the utility program for creating and editing large... |
| `HELPSM` | stopped at INPUT (needs you) | Program HELPSM.BAS Version 1 June, 1976This is the utility program for creating and editing small... |
| `HILO` | stopped at INPUT (needs you) | THIS IS THE GAME OF HI-LO |
| `HINSRT` | ran to END | HINSRT -- ALLOWS SEQUENTIAL ENTRY OF HONORS SCORES |
| `HIQ` | stopped at INPUT (needs you) | WRITTEN BY CHARLES LUND, AMERICAN SCHOOL, THE HAGUE, NETHERLANDS |
| `HIST` | needs a file or CHAIN target | PROGRAM HIST, VERSION 1A (31-AUG-73)! |
| `HISTOG` | stopped at INPUT (needs you) | HISTOG ***** STATISTICS PROGRAM |
| `HMRABI` | stopped at INPUT (needs you) | CONVERTED FROM THE ORIGINAL FOCAL PROGRAM AND MODIFIED FOR |
| `HOCKEY` | stopped at INPUT (needs you) | CONVERTED FROM BRAND X TO DIGITAL RSTS/E BY DAVID AHL |
| `HONORS` | stopped at INPUT (needs you) | HONORS - PRINTS OUT HONORS CANDIDATES |
| `HONPRO` | needs a file or CHAIN target | HONPRO- HONOR AND PROBATION LIST PRINTER |
| `HORCRE` | needs a file or CHAIN target | HORCRE.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `HORN` | needs a file or CHAIN target | HORN.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `HRANK` | stopped at INPUT (needs you) | HRANK -- RANKS HONOR SCHOLARS |
| `HSCORE` | ran to END | HSCORE -- DISPLAY OF HONORS SCORES |
| `HURKLE` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `HUTC` | needs a file or CHAIN target | HUTC.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `HUTCRE` | needs a file or CHAIN target | HUTCRE.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `HYBRID` | ran to END | Lawrence UniversityDepartment of ChemistryAppleton, Wisconsin 54911(414) 739-3681, Ext. 456 |
| `HZSCOR` | ran to END | HZSCOR -- COMPUTES MEAN & S.D HONORS EXAM! SCORE FOR EACH CATEGORY; THEN WRITES Z-SCORES! BACK IN... |
| `IMPROP` | needs a file or CHAIN target | PROGRAM NAME --> I M P R O P -- BY BOB HUNTSMAN |
| `INACNT` | stopped at INPUT (needs you) | INACNT ***** BUSINESS PROGRAM |
| `INOUT` | ran to END | INOUT ***** BUSINESS PROGRAM |
| `INPUT` | needs a file or CHAIN target | INPUT.BAS (V4A-12) EDIT 1 06/14/74 !!!!!!!! WRITTEN BY JEFFREY J. KILLEEN !!!!!!!! ASSUMPTION COL... |
| `INRAN` | ran to END | INRAN - RANDOM TEST GENERATOR INPUT PROGRAM |
| `INSTLG` | ran to END | Program INSTLG.BAS Version 1 June, 1976This is the utility program for creating and editing large... |
| `INSTSM` | ran to END | Program INSTSM.BAS Version 1 June, 1976This is the utility program for creating and editing small... |
| `INTGRT` | stopped at INPUT (needs you) | INTGRT****MATHEMATICS PROGRAM |
| `INTRO` | needs a file or CHAIN target | PROGRAM NAME --> I N T R O -- BY BOB HUNTSMAN |
| `INTXLG` | stopped at INPUT (needs you) | Program INTXLG.BAS Version 1 June, 1976This is the interactive dialogue control module for Units ... |
| `INTXSM` | stopped at INPUT (needs you) | Program INTXSM.BAS Version 1 June, 1976This is the interactive dialogue control module for Units ... |
| `INVE` | needs a file or CHAIN target | PROGRAM INVE, VERSION 1A (31-AUG-73)! |
| `INVRSE` | needs a file or CHAIN target | PROGRAM NAME --> I N V R S E -- BY BOB HUNTSMAN |
| `ISTVBK` | needs a file or CHAIN target | INSERTS NEW VENDORS INTO VENDOR BOOK! |
| `KENO` | stopped at INPUT (needs you) | KENO WRITTEN BY VINCENT FAZIO, EDISON TECH HS, ROCHESTER, NY |
| `KINEMA` | stopped at INPUT (needs you) | A BALL IS THROWN UPWARDS AT |
| `KING` | stopped at INPUT (needs you) | WRITTEN BY JIM STORER, LEXINGTON HS -- MODIFIED BY DAVE AHL, DEC |
| `KR20` | ran to END | KR20: ITEM ANALYSIS AND KUDER-RICHARDSON FORMULA 20 |
| `KWIC` | stopped at INPUT (needs you) | KWIC OPENING PROGRAM TO GET PRINTER LISTING OF DESCRIPTIONSOF PROGRAMS IN LIBRARIES R.T.O'NEILL X... |
| `LABELX` | stopped at INPUT (needs you) | LABELX -- LABEL PRINTING PROGRAM! CHOICE OF SEQ ACCESS FOR ID ORDER OR RANDOM! ACCESS FOR ZIP OR ... |
| `LABOR` | needs a file or CHAIN target | LABOR: LABOR/MANAGEMENT BARGAINING |
| `LABSET` | needs a file or CHAIN target | LABSET SETS UP PERMANENT VIRTUAL ARRAY FOR "LABOR.BAS" |
| `LATENR` | ran to END | LATENR- PROGRAM TO ENROLL STUDENTS AFTER REGULAR ENROLL |
| `LCM` | needs a file or CHAIN target | PROGRAM NAME --> L C M -- BY BOB HUNTSMAN |
| `LEASE` | stopped at INPUT (needs you) | ANALYSIS OF LEASE PURCHASEWRITTEN BY DARRYL JOHNSON & DICK D'ANGELOBENTLEY COLLEGE MAR-73 |
| `LEASIN` | stopped at INPUT (needs you) | LEASIN: LEASE INCOME |
| `LESSEE` | stopped at INPUT (needs you) | LESSEE ***** BUSINESS PROGRAM |
| `LETTER` | stopped at INPUT (needs you) | LETTER GUESSING GAME |
| `LIFE` | needs a file or CHAIN target | LIFE CLARK BAKER 3/72 C.O.G. |
| `LINE0P` | error (Too many iterations) | 500.24 - STAT11 - LINE0PLINE PLOT CONTROL MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY T... |
| `LINER` | stopped at INPUT (needs you) | GREAT GOD! NOW BE REASONABLE... |
| `LINER2` | stopped at INPUT (needs you) | GREAT GOD! NOW BE REASONABLE... |
| `LINFIT` | error (Incompatible dimensions) | MODIFIED TO RUN ON PDP-11-20 |
| `LINPRO` | stopped at INPUT (needs you) | LINPRO ***** BUSINESS PROGRAM |
| `LIST4` | ran to END | LIST4 -- PRINTS STUDENT'S ID, NAME & LOCAL ADDRESS,! PARENTS' NAMES, AND HOME ADDRESS. FILE TYPE ... |
| `LIST5` | ran to END | LIST5 -- PRINTS STUDENT'S NAME, LOCAL ADDRESS,! AND HOME ADDRESS IN STUDENT DIRECTORY FORMAT.! FI... |
| `LISTAL` | stopped at INPUT (needs you) | LAWRENCE UNIVERSITYCOMPUTER CENTERAPPLETON, WISCONSIN 54911(414) 739-3681PROGRAM NAME, VERSION AN... |
| `LISTST` | needs a file or CHAIN target | LISTST - LIST STUDENTS IN ALPHABETIC ORDER |
| `LISTX` | ran to END | LISTX -- COMPLETE LISTING FOR ANY ADDRESS FILE! WITH FIELDS IN "STD" FORMAT. |
| `LITBUL` | needs a file or CHAIN target | LITBUL -BUILD SHORT CLASS INFORMATION FOR TRANSCRIPT |
| `LITQZ` | stopped at INPUT (needs you) | CONVERTED FROM FOCAL TO BASIC BY PAM MCGINLEY |
| `LNREG1` | stopped at INPUT (needs you) | REVISED JUNE, 1972 ANDY ROTH C.C.G. |
| `LNREG2` | ran to END | LNREG2 ******* STATISTICS |
| `LNTRND` | ran to END | LNTRND ***** BUSINESS PROGRAM |
| `LOADS` | stopped at INPUT (needs you) | LOADS -- COMPUTES FACULTY LOADS |
| `LOAN` | stopped at INPUT (needs you) | LOAN: LOAN AMORTIZATION |
| `LOCEXP` | stopped at INPUT (needs you) | PRINTS EXPENDITURE REPORT BY LOCATION |
| `LOG` | stopped at INPUT (needs you) | LOG BASE E!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION ... |
| `LOGDMP` | needs a file or CHAIN target | — |
| `LOGMOD` | did not stop (1.5s) | — |
| `LOGOUT` | ran to END | LOGOUT VERSION 5 EDIT 6 03/04/73 |
| `LOGTIM` | error (I/O error) | RSTS/E SYSTEM PERFORMANCE MEASUREMENT V5B-24 ! WRITTEN BY: I.F. (BUD) DAWSONMACMILLAN BLOEDEL LTD... |
| `LOOKUP` | stopped at INPUT (needs you) | LOOKUP -- FINDS STUDENTS IN A GIVEN HS |
| `LPFLTR` | stopped at INPUT (needs you) | VERSION 1 ***** 7/31/69 |
| `LPHELP` | stopped at INPUT (needs you) | EXECUTIVE PROGRAM FOR LPRUN |
| `LRVEXP` | stopped at INPUT (needs you) | LISTS REVENUES AND EXPENDITURES FOR A FISCAL YEAR. |
| `MADLB2` | stopped at INPUT (needs you) | HERE WE GO AGAIN WITH MADLIB (NO. 2) BY DAVE AHL. THANKS TO |
| `MADLIB` | stopped at INPUT (needs you) | MADLIB STORY-WRITER BY DAVE AHL BASED ON A PROGRAM |
| `MAGIC` | stopped at INPUT (needs you) | GAME OF MAGIC SQUARE BY DAVID AHL |
| `MAIL` | needs a file or CHAIN target | MAIL - BUILD MAILER ADDRESSES |
| `MAIL2` | ran to END | USED TO ADD A NEW MAIL RECEIVER TO THE VALID LIST; MAIL.LST! |
| `MAIL3` | ran to END | USED TO FIX MAIL.TXT HEADERS SHOULD THEY BECOME INACCURATE.! |
| `MANAGE` | needs a file or CHAIN target | MANAGE [HP GAME] |
| `MARKOW` | ran to END | MARKOW*****BUSINESS PROGRAM |
| `MARQ` | stopped at INPUT (needs you) | MARQ.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `MASLST` | error (Out of data) | GENER- GENERATES THE SOLVE SYSTEM FOR SPECIFIC FILE |
| `MATCH` | needs a file or CHAIN target | MATCH -- COMPARES ID FIELDS OF ANY TWO FILES! R BERTA - 03-DEC-73 - WABASH COLLEGE |
| `MATHDI` | stopped at INPUT (needs you) | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `MCACRE` | needs a file or CHAIN target | MCACRE.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `MCAL` | stopped at INPUT (needs you) | MCAL.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `MESMAN` | error (I/O error) | MESMAN EDIT 6B-1 MARCH, 1977! PETER MULLEN |
| `MICRO` | stopped at INPUT (needs you) | MICRO ***** ENGINEERING PROGRAM |
| `MIDSM` | error (I/O error) | MIDSEM -- MID-SEMESTER GRADE REPORT |
| `MISZ` | needs a file or CHAIN target | MIS2 CLARK BAKER 8/73 DSAA |
| `MIXSPR` | stopped at INPUT (needs you) | UNITS? (GHZ,MHZ,KHZ) |
| `MLISTX` | stopped at INPUT (needs you) | MLISTX -- SPECIAL LISTING PROGRAM FOR! 'MISCELLANEOUS' FILE |
| `MNPLYF` | needs a file or CHAIN target | THE FOLLOWING PROGRAM IS DESIGNED TO BUILD THE DISK FILES |
| `MONPLY` | needs a file or CHAIN target | MONOPOLY GAME BY DAVID BARKER, SOUTHEASTERN STATE COLLEGE, DURANT, OK |
| `MOVBT1` | stopped at INPUT (needs you) | MOVES INVOICES AND PINK CHECKS TO GLFILE.EXP AFTER MID-MONTH TRANSACTIONS. |
| `MOVBT2` | needs a file or CHAIN target | MOVES BATCH FILES TO GLFILE.EXP AT END OF MONTH |
| `MOVRCP` | needs a file or CHAIN target | MOVES PAYROLL RECAP TO GENERAL LEDGER DISK |
| `MPRFD` | needs a file or CHAIN target | MAINTAINS PAYROLL FUND FILE |
| `MRCAP` | needs a file or CHAIN target | PROGRAM MRCAP, VERSION 1A (31-AUG-73)! |
| `MRCAP2` | needs a file or CHAIN target | PROGRAM MRCAP2, VERSION 1A (31-AUG-73)! |
| `MSG` | ran to END | MSG<232> RAINER VON SALESKI NOV. 74 |
| `MSTYSM` | ran to END | MOVES PAYROLL MST, MDR, AND DED FILES TO PRYSUM DISK. |
| `MTNBDT` | needs a file or CHAIN target | MAINTAINS BUDGET CODE FILE. |
| `MTNDED` | needs a file or CHAIN target | MAINTAINS "PAYROL.DED" |
| `MTNFND` | needs a file or CHAIN target | MAINTAINS "GLFILE.FND" |
| `MTNLOC` | needs a file or CHAIN target | MAINTAINS LOCATION FILE! |
| `MTNPGM` | needs a file or CHAIN target | MAINTAINS PROGRAM FILE! |
| `MTNSCR` | needs a file or CHAIN target | CREATES OR MAINTAINS SALARY CONTRACT REGISTER |
| `MTREXP` | ran to END | PRINTS MASTER EXPENDITURE REPORT |
| `MUGWMP` | stopped at INPUT (needs you) | COURTESY OF PEOPLE'S COMPUTER COMPANY |
| `MXFIB` | stopped at INPUT (needs you) | MAXIMIZES THE FUNCTION F OVER THE INTERVAL [A,B] |
| `MXTRI` | stopped at INPUT (needs you) | MAXIMIZES THE FUNCTION F OVER THE INTERVAL [A,B] |
| `NAMEC` | needs a file or CHAIN target | NAMEC - CHANGE NAME INFORMATION |
| `NAMES` | stopped at INPUT (needs you) | NAMES PROGRAM TO COLLECT STUDENT NAMES !! BY M.L. COLE 11/73 D.E.C. ! |
| `NEWAPD` | stopped at INPUT (needs you) | SETS UP NEW MONTHS ACCOUNTS PAYABLE DISK |
| `NEWGLD` | stopped at INPUT (needs you) | SETS UP NEXT MONTHS GENERAL LEDGER DISK FOR ACCOUNT[2,4]. |
| `NEWLOG` | stopped at INPUT (needs you) | — |
| `NEWPRD` | stopped at INPUT (needs you) | SETS UP NEW MONTHS PAYROLL DISK. |
| `NEWPRZ` | stopped at INPUT (needs you) | SETS UP NEW MONTHS PAYROLL DISK AND ZEROS ZERO BALANCES IN ASC FILE. |
| `NICCRE` | needs a file or CHAIN target | NICCRE.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `NICK` | stopped at INPUT (needs you) | NICK.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `NICOMA` | stopped at INPUT (needs you) | WRITTEN BY DAVID AHL, DIGITAL |
| `NMRCAL` | error (I/O error) | Lawrence UniversityDepartment of ChemistryAppleton, Wisconsin 54911(414) 739-3681, Ext. 456 |
| `NMRPLT` | error (I/O error) | Lawrence UniversityDepartment of ChemistryAppleton, Wisconsin 54911(414) 739-3681, Ext. 456 |
| `NMRSIM` | error (I/O error) | Lawrence UniversityDepartment of ChemistryAppleton, Wisconsin 54911(414) 739-3681, Ext. 456 |
| `NORTON` | error (Too many iterations) | NORTON V02.2 |
| `NOSHOW` | stopped at INPUT (needs you) | NOSHOW- DELETE NONPAYERS FROM ENROLLMENT FILES |
| `OROB` | stopped at INPUT (needs you) | OROB.BAS !!!!COMPUTER AUG. CASES IN OP. AND LOG... |
| `OUTPUT` | needs a file or CHAIN target | OUTPUT -- ALLOWS COMPOSITION OF OUTPUT FROM! ANY STANDARD FILE TYPE ON THE SYSTEM. |
| `OVHVR` | stopped at INPUT (needs you) | OVERHEAD VARIANCE PROGRAM! PROGRAMMED BY!RICHARD D'ANGELO & DARRYL JOHNSON! BENTLEY COLLEGE NOVEM... |
| `PAGE` | stopped at INPUT (needs you) | PAGE.BAS !!!! PAGE.BAS V01-AA ... |
| `PAMCAL` | stopped at INPUT (needs you) | PAMCAL V04A-2 R. LEAVITT 20-AUG-76 EDIT 2 08-JUL-77!!! PESTICIDE RESEARCH CENTER, MICHIGAN STATE ... |
| `PAMSTD` | error (I/O error) | PAMSTD V04A-2 R. LEAVITT 20-AUG-76 EDIT 4 08-JUL-77!!! PESTICIDE RESEARCH CENTER, MICHIGAN STATE ... |
| `PAPCK` | stopped at INPUT (needs you) | PRINTS ACCOUNTS PAYABLE CHECKS! |
| `PASCAL` | stopped at INPUT (needs you) | ABLE PROGRAM BY DAVE AHL |
| `PATHWY` | stopped at INPUT (needs you) | WRITTEN BY MICHAEL KASS AND ALAN SEGAL, HERRICKS HS, NY |
| `PDAC` | needs a file or CHAIN target | PRINTS DEDUCTION AMOUNTS AFTER CHANGES |
| `PDREG` | needs a file or CHAIN target | PRINTS DEDUCTION REGISTERS |
| `PENFUN` | stopped at INPUT (needs you) | PENSION FUND ANALYSIS! WRITTEN BY! RICHARD D'ANGELO & DARRYL JOHNSON! BENTLEY COLLEGE FEB '73 |
| `PICTR2` | error (Division by 0) | Finished |
| `PILGEN` | needs a file or CHAIN target | PILGEN VERSION 1 EDIT 2 4/ 8/75 |
| `PIP` | needs a file or CHAIN target | PIP CLARK BAKER 6/72 C.O.G. |
| `PIZZA` | stopped at INPUT (needs you) | PIZZA DELIVERY GAME |
| `PLOP` | needs a file or CHAIN target | PLOP - TRANSFERS STANDARD FILES INTO |
| `PLOT` | stopped at INPUT (needs you) | DEFINE YOUR FUNCTION IN THE FOLLOWING MANNER |
| `PLOTER` | error (Too many iterations) | 500.25 - STAT11 - PLOTERPLOT MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY THE DECENGINEE... |
| `POET` | error (Too many iterations) | MODIFIED AND CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `POETRY` | error (Too many iterations) | THE HOURS RISE UP PUTTING OFF STARS |
| `POINTS` | ran to END | "POINTS" IS CHAINED FROM "72PLOT" VIA "AXES" AND "LABELS".SEE DOCUMENTATION OF "72PLOT" FOR RUN-I... |
| `POLSUB` | stopped at INPUT (needs you) | POLSUB: POLYMONIAL SUBTRACTION |
| `POLY` | stopped at INPUT (needs you) | POLY ADAPTED BY DSAA |
| `POOUT` | needs a file or CHAIN target | COMPUTES OUTSTANDING BALANCE OF P.O. FOR EACH FISCAL YEAR. |
| `PPCKRE` | stopped at INPUT (needs you) | PRINT PAYABLES CHECK REGISTER |
| `PR3X5` | needs a file or CHAIN target | PRINT 3X5 CARDS FOR PAYROLL |
| `PRBOOK` | needs a file or CHAIN target | PRINTS PAYROLL NAME AND ADDRESS BOOK. |
| `PRCRB` | needs a file or CHAIN target | PRE-PAYROLL COMPUTATION PROGRAM |
| `PRCRG` | needs a file or CHAIN target | PRINT PAYROLL RECONCILATION CHECK REGISTER |
| `PRCSB` | needs a file or CHAIN target | PRE-PAYROLL COMPUTATION PROGRAM FOR SUPPLEMENTARY PAYROLL! |
| `PRCVB` | needs a file or CHAIN target | PRE-PAYROLL COMPUTATION PROGRAM FOR VOID CHECKS. |
| `PREENV` | ran to END | PRINTS EMPLOYEE NAME AND ADDRESS ON ENVELOPES! |
| `PRINST` | stopped at INPUT (needs you) | INSERT PAYROLL MASTER CARDS AND NAME AND ADDRESS CARDS |
| `PRINT` | needs a file or CHAIN target | — |
| `PRMMT` | needs a file or CHAIN target | MAINTAIN PAYROLL MASTER FILE |
| `PROGAL` | stopped at INPUT (needs you) | PROGRAM NAME --> P R O G A L -- BY BOB HUNTSMAN |
| `PROGAS` | stopped at INPUT (needs you) | PROGRAM NAME --> P R O G A S -- BY BOB HUNTSMAN |
| `PROGB` | needs a file or CHAIN target | PROGB- BUILD AND ADD TO THE PROG FILE |
| `PRRCW` | stopped at INPUT (needs you) | PRINT THE PAYROLL CHECKS |
| `PRRDED` | needs a file or CHAIN target | PAYROLL DEDUCTION COMPUTATIONSPROGRAM NAME: PRRDED BY CWR |
| `PRRJE` | needs a file or CHAIN target | TAKE JOURNAL ENTRIES FROM PRRSUM AND ADD TO JOURNAL (PRJ) |
| `PRRREG` | needs a file or CHAIN target | PRINT PAYROLL CHECK REGISTER |
| `PRRSUM` | needs a file or CHAIN target | REGULAR PAYROLL DEDUCTION COMPUTATIONS |
| `PRSCW` | stopped at INPUT (needs you) | MAKE SUPPLEMENTRY PAYROLL CHECK ENTRIES |
| `PRSDED` | needs a file or CHAIN target | SUPPLEMENTRY PAYROLL DEDUCTION COMPUTATIONSPROGRAM NAME: PRSDED BY CWR |
| `PRSREG` | needs a file or CHAIN target | PRINT SUPPLEMENTRY PAYROLL CHECK REGISTER |
| `PRSSUM` | needs a file or CHAIN target | SUPPLEMENTRY PAYROLL COMPUTATION PROGRAM |
| `PRTACC` | needs a file or CHAIN target | PRINT ANALYSIS OF SALARY CONTRACT CHANGES |
| `PRTGLR` | stopped at INPUT (needs you) | PRINTS GENERAL LEDGER REPORT. |
| `PRTGML` | stopped at INPUT (needs you) | PRINTS GUMMED LABELS FOR TIME CARDS. |
| `PRTIME` | error (I/O error) | RSTS/E SYSTEM PERFORMANCE MEASUREMENT V5B-24! WRITTEN BY:I.F. (BUD) DAWSONMACMILLAN BLOEDEL LTD.1... |
| `PRTMST` | needs a file or CHAIN target | PRINTS NEW GENERAL LEDGER MASTER FILE PRE-LIST! |
| `PRTPRJ` | needs a file or CHAIN target | PRINTS PAYROLL JOURNAL |
| `PRTPRO` | needs a file or CHAIN target | PRINT PAYROLL JOURNAL OBLIGATION! |
| `PRTRDR` | needs a file or CHAIN target | PRINTS RETIREMENT DEDUCTION REPORT |
| `PRTTSA` | needs a file or CHAIN target | PRINTS TSA ACCOUNT LISTING |
| `PRTYQR` | stopped at INPUT (needs you) | PRINTS YEAR TO DATE QUARTERLY REPORT! |
| `PRTYTD` | needs a file or CHAIN target | PRINTS YEAR TO DATE REPORT! |
| `PRVSUM` | needs a file or CHAIN target | VOID PAYROLL COMPUTATION PROGRAM |
| `PRZBF` | needs a file or CHAIN target | SETS SCALARS TO ZERO FOR TCF, PLF, & PAF. |
| `PSFNPL` | needs a file or CHAIN target | DO YOU WISH TO PLOT ANOTHER FUNCTION ON THE SAME AXIS |
| `PVBOOK` | needs a file or CHAIN target | PRINTS VENDOR BOOK |
| `RANDEV` | ran to END | SAMPLE PROGRAM TO DEMONSTRATE RANDEV |
| `RANDOM` | stopped at INPUT (needs you) | RANDOM: RANDOM NUMBER GENERATOR |
| `RANK` | needs a file or CHAIN target | PROGRAM RANK, VERSION 1A (31-AUG-73)! |
| `RANK0C` | error (Too many iterations) | 500.22 - STAT11 - RANK0CRANK CORRELATION MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY TH... |
| `RANKER` | error (Too many iterations) | RANKER -- RANKS A PARTICULAR CLASS BY CUM GPA! USING MASTER GPA FILE. BASED ON 'SORTX' PROGRAM. |
| `RATIO` | stopped at INPUT (needs you) | HP BASIC PROGRAM LIBRARY |
| `RECADD` | needs a file or CHAIN target | RECADD- ADD STUDENTS TO A CLASS AND RECORD THEIR GRADE |
| `RECORD` | stopped at INPUT (needs you) | RECORD -- GRADE RECORDING PROGRAM FOR WABASH COLLEGE |
| `REDUCE` | needs a file or CHAIN target | PROGRAM NAME --> R E D U C E -- BY BOB HUNTSMAN |
| `REGCOR` | needs a file or CHAIN target | REGCOR HEWLETT-PACKARD #A404-36054A |
| `REGRES` | error (Too many iterations) | 500.17 - STAT11 - REGRESLINEAR REGRESSION MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY T... |
| `REGS` | needs a file or CHAIN target | PROGRAM REGS, VERSION 1A (31-AUG-73)! |
| `REMOTE` | ran to END | R E M O T E |
| `REMOVE` | stopped at INPUT (needs you) | REMOVE.BAS !!!! REMOVE V01-AA ... |
| `REPORT` | needs a file or CHAIN target | REPORT - REPORT CARD PROGRAM |
| `REPRO2` | ran to END | REPRO2 |
| `REPROF` | needs a file or CHAIN target | REPROF |
| `RESI` | needs a file or CHAIN target | PROGRAM RESI, VERSION 1A (31-AUG-73)! |
| `RESIPG` | ran to END | RESTORES INVOICE, PURCHASE ORDER, AND G. J. FILES FROM DECTAPE! |
| `RETREV` | stopped at INPUT (needs you) | RETREV -- RETRIEVES FILE WHICH HAS BEEN SORTED;! KEY FILE IS IDENTIFIED BY TYPE OF SORT.! (IDC, C... |
| `REVEXP` | needs a file or CHAIN target | COMPUTES TOTAL REVENUES AND EXPENDITURES AND DIFFERENCE FOR EACH FUND. |
| `REVRSE` | stopped at INPUT (needs you) | REVERSE WRITTEN BY BOB ALBRECHT, PEOPLE'S COMPUTER CO |
| `RNKLST` | needs a file or CHAIN target | PROGRAM NAME: "RNKLST" |
| `ROCKSP` | stopped at INPUT (needs you) | THIS PROGRAM ALLOWS YOU TO PLAY THE OLD GAME OF |
| `ROCKT1` | stopped at INPUT (needs you) | WRITTEN BY ERIC PETERS, DIGITAL |
| `ROMINT` | stopped at INPUT (needs you) | VERSION 1 7/31/69 |
| `ROOTER` | stopped at INPUT (needs you) | ROOTER ***** MATHEMATICS PROGRAM |
| `ROOTS` | stopped at INPUT (needs you) | FINDS ROOT OF AN EQUATION OVER THE INTERVAL [A,B] |
| `ROTATE` | stopped at INPUT (needs you) | GAME OF 'ROTATE' BY DAVE AHL. ENJOY !! |
| `ROULET` | stopped at INPUT (needs you) | GAME OF ROULETTE WRITTEN BY DAVID JOSLIN |
| `RSTRT` | error (I/O error) | TYPE THE NUMBER OF THE OPTION YOU WANT. |
| `RTSNAM` | needs a file or CHAIN target | RTSNAM |
| `RUSROU` | stopped at INPUT (needs you) | HIT '1' TO SPIN CHAMBER AND PULL TRIGGER. |
| `S1311R` | stopped at INPUT (needs you) | S1311R DISK REFRESH - V01 |
| `S1401` | needs a file or CHAIN target | NOTES:R$ THIS IS YOUR RUN-TIME SYSTEM'S NAMEN$ THIS IS THE NAME AND ACCOUNT OF A DUMMY (0 LENGTH)... |
| `SALARY` | needs a file or CHAIN target | PRINT SALARY PAYMENT SCHEDULE |
| `SALES` | stopped at INPUT (needs you) | SALES*****BUSINESS PROGRAM |
| `SALVO1` | error (Too many iterations) | YOU ARE ON A BATTLEFIELD WITH 4 PLATOONS AND YOU |
| `SAVING` | stopped at INPUT (needs you) | THIS PROGRAM CALCULATES THE AMOUNT OF MONEY THAT |
| `SCATTE` | error (Too many iterations) | 500.26 - STAT11 - SCATTESCATTER DIAGRAM MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY THE... |
| `SCH002` | needs a file or CHAIN target | PROGRAM BUILDS STUDY HALL MASTER FILE FROM CARDS |
| `SCH003` | needs a file or CHAIN target | INVALID CODE IN COLUMN 80 |
| `SCHED` | needs a file or CHAIN target | SCHED - LIST STUDENTS SCHEDULE |
| `SCHEDU` | stopped at INPUT (needs you) | SCHEDU -- STUDENT CLASS SCHEDULES! USING COURSE CREDITS. |
| `SCORES` | stopped at INPUT (needs you) | SCORES: COMPUTES MEAN, STANDARD DEVIATION AND STANDARD |
| `SELEX2` | stopped at INPUT (needs you) | SELEX2 - SELECTS STUDENT'S NAME, PARENT'S ADDRESS |
| `SEQCK` | ran to END | SEQCK -- SEQUENCE CHECKER |
| `SFNPLT` | needs a file or CHAIN target | DO YOU WISH TO PLOT ANOTHER FUNCTION ON THE SAME AXIS |
| `SIMEQN` | stopped at INPUT (needs you) | SIMEQN *** MATHEMATICS PROGRAM |
| `SIN` | stopped at INPUT (needs you) | SIN!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION RSTS/E ... |
| `SINGEN` | error (Out of data) | SINGEN- GENERATES SINGLE PROGRAMS FOR A SOVLE SYSTEM |
| `SINH` | stopped at INPUT (needs you) | SINH!! KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION RSTS/E... |
| `SIPRAC` | ran to END | SIPRAC: PRACTICE WITH SIGNED NUMBERS |
| `SKOOL1` | error (Too many iterations) | SKOOL1 -- ALLOWS INPUT OF SELECTED HIGH SCHOOL! CODES FOR USE WITH SELECTOR PROGRAM 'SKOOL2'. |
| `SKOOL2` | error (Subscript out of range) | SKOOL2 -- HIGH SCHOOL CODE SELECTOR PROGRAM! FOR ADMISSIONS FILE (ONLY) |
| `SMOG` | stopped at INPUT (needs you) | ABLE SMOG SIMULATION PROGRAM BY DAVE AHL |
| `SNOOPY` | stopped at INPUT (needs you) | DIRECT YOUR DOG TO ANY OF THE FOLLOWING FILES: |
| `SORT` | stopped at INPUT (needs you) | BEGIN SORTING |
| `SORTF` | error (Too many iterations) | SORTF -- WCIS FLOATING-POINT DISK SORT |
| `SORTX` | error (Too many iterations) | SORTX -- WCIS RECORD I/O DISK SORT! KEY LENGTH 1-6 BYTES; BLOCKING 1-63 R/B. |
| `SPACWR` | stopped at INPUT (needs you) | PROGRAM SIMULATES TV PROGRAM STARTREK |
| `SPEEDA` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `SPEEDD` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `SPEEDM` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `SPEEDS` | stopped at INPUT (needs you) | THE CURRENT RECORD FOR |
| `SPELL` | needs a file or CHAIN target | PROGRAM NAME --> S P E L L -- BY BOB HUNTSMAN |
| `SPHERE` | ran to END | SPHERE ***** MATHEMATICS PROGRAM |
| `SPLAT` | needs a file or CHAIN target | CONVERTED TO RSTS/E BY DAVID AHL, DIGITAL |
| `SPRING` | stopped at INPUT (needs you) | SPRING THING BY CLARK BAKER 2/72 C.O.G. |
| `SQRS` | stopped at INPUT (needs you) | REVISED APRIL, 1972 BY ED BAKER AND ANDY ROTH |
| `SQRZ` | stopped at INPUT (needs you) | SQR(Z) ***** MATHEMATICS PROGRAM |
| `SQUARE` | stopped at INPUT (needs you) | PROGRAM NAME -SQUARE- BY BOB HUNTSMAN |
| `SQUARZ` | error (Too many iterations) | SQUARZ ***** MATHEMATICS PROGRAM |
| `SRVDAT` | ran to END | "HOW DID YOU FIRST HEAR ABOUT WABASH?" |
| `STAT` | stopped at INPUT (needs you) | H. DORFMAN, PIB, 8/1/69 |
| `STAT00` | ran to END | 500.00 - STAT11 - STAT00PROGRAM DESCRIPTION AND PROGRAM TABLE OF CONTENTS |
| `STAT1` | ran to END | MODIFIED TO RUN ON PDP-11-20 |
| `STAT11` | error (Too many iterations) | 500.10 - STAT11 - STAT11STAT11 ENTRY MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY THE DE... |
| `STAT2` | error (Out of data) | STAT2 ******** STATISTICS |
| `STAT3` | ran to END | STAT3 ****** STATISTICS PROGRAM |
| `STATCM` | error (RETURN without GOSUB) | 500.11 - STAT11 - STATCMSTATISTICAL ANAYLSIS COMMAND MODULERELEASED FOR SUBMISSION TO THE DECUS L... |
| `STEPWI` | error (RETURN without GOSUB) | 500.18 - STAT11 - STEPWISTEP-WISE REGRESSION MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY B... |
| `STKINC` | needs a file or CHAIN target | STKINC ***** BUSINESS PROGRAM |
| `STKRTN` | stopped at INPUT (needs you) | STKRTN ***** BUSINESS PROGRAM |
| `STKSMO` | ran to END | STKSMO ***** BUSINESS PROGRAM |
| `STKVAL` | stopped at INPUT (needs you) | STKVAL ***** BUSINESS PROGRAM |
| `STMGEP` | stopped at INPUT (needs you) | SORTS 'EXP' AND MERGES IT INTO THE YEARLY 'GLR' FILE! |
| `STMGMT` | stopped at INPUT (needs you) | ARRANGES GENERAL LEDGER BEGINNING BALANCE FORWARD FILEBY A G.L. SORT AND MERGES IT INTO 'GLR' FILE! |
| `STMGVL` | needs a file or CHAIN target | SORT AND MERGE MONTHLY VENDOR LIST! |
| `STOC` | needs a file or CHAIN target | STOC -BUILD CLASS FILE FROM STUDENT FILE |
| `STOCK` | stopped at INPUT (needs you) | STOCK MARKET SIMULATION -STOCK |
| `STOPB` | needs a file or CHAIN target | STOPB: MATH CALCULATOR PACKAGE |
| `STORY` | error (Subscript out of range) | PROGRAM NAME --> S T O R Y -- BY BOB HUNTSMAN |
| `STU004` | needs a file or CHAIN target | STU004 |
| `STU005` | needs a file or CHAIN target | PROGRAM NAME: "STU005" |
| `STU006` | needs a file or CHAIN target | PROGRAM NAME: "STU006" |
| `STU007` | needs a file or CHAIN target | PROGRAM NAME:STU007 |
| `STU008` | needs a file or CHAIN target | PROGRAM NAME "STU008" |
| `STU010` | needs a file or CHAIN target | — |
| `STU016` | needs a file or CHAIN target | PROGRAM NAME* "STU015" |
| `STU017` | needs a file or CHAIN target | PROGRAM NAME:"STU017" |
| `STU022` | needs a file or CHAIN target | PGM NAME STU022 23-OCT-73 |
| `STU027` | needs a file or CHAIN target | PROGRAM NAME STU027 |
| `STU028` | needs a file or CHAIN target | PROGRAM NAME STU028 |
| `STU031` | needs a file or CHAIN target | PROGRAM NAME:"STU031" |
| `STU032` | needs a file or CHAIN target | PROGRAM NAME STU032 |
| `STU045` | needs a file or CHAIN target | PROGRAM WRITES LETTER TO PARENTS OF STUDENTS WITH MORE THANTEN CLASS CUTS IN A QUARTER. |
| `STU046` | stopped at INPUT (needs you) | — |
| `STU050` | needs a file or CHAIN target | PROGRAM NAME:"STU050" |
| `STU055` | needs a file or CHAIN target | PROGRAM NAME:"STU055" |
| `STU060` | needs a file or CHAIN target | PROGRAM NAME: "STU060 |
| `STU105` | needs a file or CHAIN target | PROGRAM NAME:"STU105" |
| `STU110` | needs a file or CHAIN target | : PROGRAM NAME: "STU110" |
| `STU115` | needs a file or CHAIN target | PROGRAM NAME:"STU115" |
| `STU116` | needs a file or CHAIN target | PROGRAM NAME "STU116" |
| `STU500` | needs a file or CHAIN target | PROGRAM NAME:"STU500" |
| `STU501` | needs a file or CHAIN target | PROGRAM NAME: "STU501" |
| `STU502` | needs a file or CHAIN target | PROGRAM NAME:"STU502 |
| `STU504` | needs a file or CHAIN target | PROGRAM NAME-"STU504" |
| `STU505` | needs a file or CHAIN target | PROGRAM NAME "STU505" |
| `STU535` | needs a file or CHAIN target | PROGRAM NAME "STU535" |
| `STU600` | needs a file or CHAIN target | PROGRAM NAME: "STU600" |
| `STU605` | needs a file or CHAIN target | PROGRAM NAME: "STU605" |
| `STU606` | needs a file or CHAIN target | PROGRAM NAME*STU606 |
| `STU607` | needs a file or CHAIN target | PROGRAM NAME: STU607 |
| `STU700` | needs a file or CHAIN target | PROGRAM NAME:"STU700 |
| `STU705` | needs a file or CHAIN target | PROGRAM NAME:"STU705" |
| `STU707` | needs a file or CHAIN target | PROGRAM NAME: "STU707" |
| `STU708` | needs a file or CHAIN target | PROGRAM NAME: "STU708" |
| `STU709` | needs a file or CHAIN target | PROGRAM NAME:"STU709" |
| `STU800` | needs a file or CHAIN target | PROGRAM NAME: "STU800" |
| `STU801` | needs a file or CHAIN target | PROGRAM NAME: "STU801" |
| `STU803` | needs a file or CHAIN target | :PROGRAM NAME: "STU803" |
| `STU804` | needs a file or CHAIN target | PROGRAM NAME: "STU804" |
| `STU805` | needs a file or CHAIN target | PROGRAM NAME: "STU805" |
| `STU833` | needs a file or CHAIN target | PROGRAM NAME:"STU833" |
| `STUDI` | needs a file or CHAIN target | STUDI- INITIALIZE STUDENT FILES |
| `STUXX2` | needs a file or CHAIN target | PROGRAM NAME:"STUXX2 |
| `SUB` | needs a file or CHAIN target | PROGRAM NAME --> S U B -- BY BOB HUNTSMAN |
| `SUBIN` | ran to END | SUBIN -- CREATES VC INDEX FILE FOR! SUBJECT CODES (USED WITH GRADES) |
| `SUMGPH` | error (I/O error) | RSTS/E SYSTEM PERFORMANCE MEASUREMENT - V5B-24! WRITTEN BY :I.F. (BUD) DAWSONMACMILLAN BLOEDEL LT... |
| `SUN` | error (I/O error) | PROGRAM SUN, VERSION 1A (31-AUG-73)! |
| `SUN2` | error (I/O error) | PROGRAM SUN2, VERSION 1A (31-AUG-73)! |
| `SUNSET` | ran to END | SUNSET |
| `SUPAPD` | needs a file or CHAIN target | SETS UP ORIGINAL ACCOUNTS PAYABLE DISK FILES! |
| `SUPGLD` | needs a file or CHAIN target | SETS UP ORIGINAL GENERAL LEDGER DISK! |
| `SUPPRD` | needs a file or CHAIN target | SETS UP ORIGINAL PAYROLL DISK |
| `SURVEY` | stopped at INPUT (needs you) | SURVEY -- TALLY OF ADMISSIONS SURVEY OF! MATRICULANTS ET. AL. |
| `SYNONM` | stopped at INPUT (needs you) | ABLE PROGRAM CONVERTED TO BASIC-PLUS BY DAVE AHL, DIGITAL |
| `SYSELF` | error (Undefined function) | SYSELF VERSION 1(3) 04/15/75!! WRITTEN BY CHARLES R. GEHMAN! MATRIX SOFTWARE COMPANY!! THIS PROGR... |
| `T0TEST` | error (Too many iterations) | 500.20 - STAT11 - T0TESTT - TEST MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY THE DECENG... |
| `TALLY` | needs a file or CHAIN target | TALLY - COUNT CLASS ENROLLMENTS |
| `TALLY2` | stopped at INPUT (needs you) | TALLY2- PRINT ENROLLMENTS CHAINED FROM TALLY OR STAND ALONE |
| `TARGET` | stopped at INPUT (needs you) | YOU ARE THE WEAPONS OFFICER ON THE STAR SHIP ENTERPRISE |
| `TAXINF` | stopped at INPUT (needs you) | PRINT TAX DEDUCTIONS FOR HAND WRITTEN CHECKSPROGRAM NAME: TAXINF BY CWR |
| `TECO6B` | needs a file or CHAIN target | TECO6B - CCL HANDLER FOR TECO-11 RUN-TIME SYSTEM |
| `TEKDEM` | error (Undefined function) | TEKDEM.BAS VERSION 6A EDIT 1 6-APR-76 |
| `TENNIS` | stopped at INPUT (needs you) | ABLE PROGRAM WRITTEN BY V. NAHIGIAN AND DAVE AHL |
| `TERM` | needs a file or CHAIN target | TERM- BUILD TERMINAL FILES |
| `TERMAD` | needs a file or CHAIN target | TERMAD- ADD TERMINAL ENROLLMENT TO FILES |
| `TEST` | needs a file or CHAIN target | PROGRAM TEST, VERSION 1A (31-AUG-73)! |
| `TEST1` | stopped at INPUT (needs you) | THIS PROGRAM CALCULATES SIMPLE AND COMPOUND INTEREST |
| `TIMER` | error (Too many iterations) | LAWRENCE UNIVERSITYCOMPUTER CENTERAPPLETON, WISCONSIN 54911(414) 739-3681, EXT 564PROGRAM NAME, V... |
| `TMFCEV` | stopped at INPUT (needs you) | TMFCEV ***** ENGINEERING PROGRAM |
| `TOWER` | stopped at INPUT (needs you) | INITIALIZE |
| `TRAIN` | stopped at INPUT (needs you) | TIME - SPEED - DISTANCE EXERCISE |
| `TRANSF` | stopped at INPUT (needs you) | 500.15 - STAT11 - TRANSFDATA TRANSFORMATION MODULERELEASED FOR SUBMISSION TO THE DECUS LIBRARY BY... |
| `TRAP` | stopped at INPUT (needs you) | COPYRIGHT 1972 PEOPLE'S COMPUTER COMPANY |
| `TRCK1` | stopped at INPUT (needs you) | TRCK.1**CALCULATE TRUCK FFREIGHT RATES**VERSION 1**30JUL1 |
| `TREK` | error (Protection violation) | PROGRAM SIMULATES TV PROGRAM STARTREK |
| `TRIAN1` | stopped at INPUT (needs you) | TYPED IN BY P A PHOTOPOULOS! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION RSTS/E V06C |
| `TRIANG` | stopped at INPUT (needs you) | KEYED IN BY TIMOTHY SHANE MCCOY! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION RSTS/E V06C! |
| `TRUINT` | stopped at INPUT (needs you) | TRUINT ***** BUSINESS PROGRAM |
| `TSTAPP` | ran to END | — |
| `TUTR02` | stopped at INPUT (needs you) | WELL, I'M GLAD YOU MADE IT. I'VE BEEN WAITING FOR YOU SO THAT |
| `TUTR03` | stopped at INPUT (needs you) | NOT A VALID CHOICE. TRY AGAIN. WHICH |
| `TUTR04` | stopped at INPUT (needs you) | NO SUCH CHOICE. TRY AGAIN. WHICH |
| `TUTR05` | stopped at INPUT (needs you) | I'M BACK AGAIN. GLAD YOU'RE STILL HERE. LET'S SEE........ |
| `TUTR06` | stopped at INPUT (needs you) | BACK AGAIN? GOOD. AND I HOPE YOU'RE ALL READY FOR YOUR SIXTH |
| `TUTR07` | stopped at INPUT (needs you) | NO SUCH CHOICE. LETS TRY AGAIN - WHICH ONE |
| `TUTR08` | stopped at INPUT (needs you) | O.K., WE'LL TRY A PROBLEM: REQUIRED, COMPUTE SUCCESSIVE VALUES |
| `TUTR09` | stopped at INPUT (needs you) | WELCOME TO LESSON 9. WE BRIEFLY INVESTIGATED THE TAPE UNIT LAST |
| `TUTR10` | stopped at INPUT (needs you) | PLEASE ANSWER YES OR NO |
| `TUTR14` | stopped at INPUT (needs you) | GLAD TO SEE YOU AGAIN. I HOPE YOU HAVE BEEN PRACTICING |
| `TUTR16` | stopped at INPUT (needs you) | IN THE PREVIOUS SESSION,YOU WERE ASKED TO PERFORM SOME OPERATIONS |
| `TUTR17` | stopped at INPUT (needs you) | YOU MUST HAVE DIALED THE WRONG NUMBER. YOU |
| `TVPLOT` | stopped at INPUT (needs you) | ORIGINALLY WRITTEN IN FOCAL BY MARY COLE |
| `TYPICH` | needs a file or CHAIN target | — |
| `TYPIST` | stopped at INPUT (needs you) | TYPIST.BAS !!!! ORIGIN - DARTMOUTH COLLEGE ... |
| `UGLY` | stopped at INPUT (needs you) | PROGRAM 'UGLY' |
| `UNEXRT` | needs a file or CHAIN target | UNENCUMBER AND EXPENDITURE REPORT |
| `UNRDCE` | needs a file or CHAIN target | PROGRAM NAME --> U N R D C E -- BY BOB HUNTSMAN |
| `UPCOPY` | needs a file or CHAIN target | UPCOPY -- DK COPY ROUTINE FOR USE WITH! UPDATE FILES |
| `UPTIME` | error (Undefined function) | UPTIME -- UTILITY TO DISPLAY CURRENT SYSTEM UPTIME! AND LAST BOOT TIME |
| `VT05` | stopped at INPUT (needs you) | KEYED IN BY TIMOTHY SHANE MCCOY ! AT CENTRAL STATE UNIVERSITY! ON PDP 11/45! VERSION RSTS/E V6C! |
| `WAVES` | stopped at INPUT (needs you) | WAVES: SUM OF TWO WAVES |
| `WEKDAY` | stopped at INPUT (needs you) | ENTER TODAY'S DATE IN THIS FORM: MONTH,DAY, YEAR |
| `WHEELS` | stopped at INPUT (needs you) | WHEELS: AUTO PURCHASE AND MAINTENANCE SYSTEM |
| `WORD` | stopped at INPUT (needs you) | WRITTEN BY CHRIS REID, LEXINGTON HS, '73 |
| `WORKER` | needs a file or CHAIN target | WORKER -COMBINED PROGRAM TO DROP,ADD,& PRINT SCHEDULES |
| `WORLDM` | stopped at INPUT (needs you) | WORLD MODEL INSTRUCTIONS. CHAINS TO '$WORLDD'. |
| `WRIST` | ran to END | 27-FEB-74 J. WARDEN WABASH COLLEGE **! |
| `XREF` | stopped at INPUT (needs you) | LAWRENCE UNIVERSITYCOMPUTER CENTERAPPLETON, WISCONSIN 54911(414) 739-3681, EXT 564PROGRAM NAME, V... |
| `XVAR` | stopped at INPUT (needs you) | XVAR - Changes variable names |
| `ZEROBF` | needs a file or CHAIN target | ZERO MST BALANCE FORWARD EXP. AND REV. |
| `ZIPX` | ran to END | ZIPX -- SELECTS RECORDS FROM MASTER FILE! BY ZIP CODE AREAS DEFINED IN ZIP AREA FILE! 'ZIPX'. ARE... |
| `ZOOP` | needs a file or CHAIN target | IT IS TEMPORARILY INOPERATIVE |

