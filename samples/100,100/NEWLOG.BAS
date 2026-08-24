10 INPUT 'LOG NAME'; N$ : OPEN N$ FOR OUTPUT AS FILE 12%
20 DIM #12%, B% (255%), B$ (32763%) = 128%
30 INPUT 'MAXIMUM NUMBER OF MESSAGES' ; N% : N% = 250% UNLESS N%
40 N% = N%-1% : B$ (N%) = '' : MAT B% = ZER : B% (7%) = N%
50 B$ (I%) = '' FOR I% = 0% TO N%-1% : B% (0%) = 0%
60 CLOSE 12%
100 END
