// 2.0.1: autouzupełnianie Imię/QTH w logu – tylko puste pola, bez nadpisywania
const {lkAutofill,lkReset}=require("../web/lkfill.js");
let fails=0;const eq=(n,a,b)=>{const x=JSON.stringify(a),y=JSON.stringify(b);if(x!==y){fails++;console.log("FAIL",n,x,y)}};
const info={call:"DL1ABC",name:"Hans",qth:"Berlin"};
eq("puste",lkAutofill(info,"dl1abc",{name:"",qth:""}),{name:"Hans",qth:"Berlin",nameAuto:true,qthAuto:true});
eq("ręczne imię zostaje",lkAutofill(info,"DL1ABC",{name:"Jan",qth:""}),{name:"Jan",qth:"Berlin",qthAuto:true});
eq("ręczne QTH zostaje",lkAutofill(info,"DL1ABC",{name:"",qth:"Bonn"}),{name:"Hans",qth:"Bonn",nameAuto:true});
eq("inny znak",lkAutofill(info,"SP9XYZ",{name:"",qth:""}),{name:"",qth:""});
eq("brak danych",lkAutofill({call:"DL1ABC"},"DL1ABC",{name:"",qth:""}),{name:"",qth:""});
eq("spacje",lkAutofill({call:"DL1ABC",name:"  Hans  ",qth:""},"DL1ABC",{name:"  ",qth:""}),{name:"Hans",qth:"",nameAuto:true});
const s=lkAutofill(info,"DL1ABC",{name:"",qth:""});
eq("reset czyści auto",lkReset(s),{name:"",qth:"",nameAuto:false,qthAuto:false});
eq("reset nie rusza ręcznych",lkReset({name:"Jan",qth:"X",nameAuto:false,qthAuto:false}),{name:"Jan",qth:"X",nameAuto:false,qthAuto:false});
eq("drugie wywołanie nie nadpisuje",lkAutofill({call:"DL1ABC",name:"Inny",qth:"Inne"},"DL1ABC",s),s);
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("lkfill OK");
