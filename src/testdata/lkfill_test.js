// 2.0.1: autouzupełnianie Imię/QTH w logu – tylko puste pola, bez nadpisywania
const {lkAutofill,lkReset,lkDir}=require("../web/lkfill.js");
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
// stopnie przy znaku (prośba Jeffa): z lokatora dokładnie, bez lokatora „~” do środka kraju, długa droga w dymku
eq("z lokatora",lkDir([10419,317],[10300,320],"km","Japan"),{t:"10419 km · 317°",tip:"SP 317° · LP 137°"});
eq("bez lokatora",lkDir(null,[10300,20],"km","Japan"),{t:"~10300 km · ~20°",tip:"SP ~20° · LP ~200° (~ Japan)"});
eq("360 = 0",lkDir([5,360],null,"km","").t,"5 km · 0°");
eq("nic nie wiadomo",lkDir(null,undefined,"km","Japan"),null);
// „dupe” przychodzi po „lookup” i nie może zamazać pełniejszych danych tej samej stacji
{const src=require("fs").readFileSync(require("path").join(__dirname,"../web/v1.js"),"utf8").match(/case "dupe":(if\(m\.call.*?)if\(m\.dupe\)/)[1]+"}";
 const run=(lkCur)=>{let r=0;new Function("m","$","lkCur","renderLk",src)({call:"JA1ABC",info:{call:"JA1ABC"}},()=>({value:"ja1abc"}),lkCur,()=>r++);return r};
 eq("dupe nie zamazuje",run({call:"JA1ABC",grid:"PM95"}),0);eq("dupe bez danych pokazuje",run(null),1);eq("dupe po innym znaku",run({call:"DL1ABC"}),1)}
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("lkfill OK");
