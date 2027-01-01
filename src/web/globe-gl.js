// SPDX-License-Identifier: GPL-3.0-only
// Kula DX: rysowanie w WebGL2 bez bibliotek. Ziemia, atmosfera, zorza, Księżyc i gwiazdy powstają w jednym programie dla każdego punktu ekranu
// (promień z kamery przecina kulę), łuki to paski 64 odcinków (ostatnia liczba łuku: jaka część już narysowana, 0 = cały), stacje to punkty. Obliczenia: globe-core.js, okno i obsługa: globe.js.
// Mapy: NASA Blue Marble i Black Marble oraz granice Natural Earth (domena publiczna); zorza: NOAA OVATION (spacewx.go).
"use strict";
function globeGL(cv,tex){
const gl=cv.getContext("webgl2",{antialias:true,powerPreference:"high-performance"});if(!gl)return null;
const HEAD=`#version 300 es
precision highp float;uniform vec3 C,X,Y,Z,sun;uniform vec2 res;uniform float T,foc;`;
const prog=(v,f)=>{const p=gl.createProgram();for(const [t,s] of [[gl.VERTEX_SHADER,v],[gl.FRAGMENT_SHADER,f]]){const h=gl.createShader(t);gl.shaderSource(h,HEAD+s);gl.compileShader(h);if(!gl.getShaderParameter(h,gl.COMPILE_STATUS))throw Error(gl.getShaderInfoLog(h));gl.attachShader(p,h)}
 gl.linkProgram(p);if(!gl.getProgramParameter(p,gl.LINK_STATUS))throw Error(gl.getProgramInfoLog(p));const u={};return {p,u:n=>u[n]??=gl.getUniformLocation(p,n)}};
const VQ=`void main(){vec2 p=vec2(gl_VertexID==1?3.:-1.,gl_VertexID==2?3.:-1.);gl_Position=vec4(p,0,1);}`;
const FQ=`out vec4 o;uniform sampler2D day,nb,aur;uniform vec3 mp,Q,Qn,Qe,bc[3];uniform float aon,lights,brd,mr,sn,foc0,grid,grey,reach[144];uniform int nr;
float h1(vec3 p){p=fract(p*.3183099+.1);p*=17.;return fract(p.x*p.y*p.z*(p.x+p.y+p.z));}
float ns(vec3 x){vec3 i=floor(x),f=fract(x);f=f*f*(3.-2.*f);return mix(mix(mix(h1(i),h1(i+vec3(1,0,0)),f.x),mix(h1(i+vec3(0,1,0)),h1(i+vec3(1,1,0)),f.x),f.y),mix(mix(h1(i+vec3(0,0,1)),h1(i+vec3(1,0,1)),f.x),mix(h1(i+vec3(0,1,1)),h1(i+vec3(1,1,1)),f.x),f.y),f.z);}
vec2 sph(vec3 O,vec3 d,float r){float b=dot(O,d);vec3 h=O-d*b;float q=r*r-dot(h,h);return q<0.?vec2(1e9,-1e9):vec2(-b-sqrt(q),-b+sqrt(q));}
vec3 stars(vec3 d){vec3 c=vec3(0);for(int k=0;k<2;k++){float s=k==0?70.:150.;vec3 g=d*s,i=floor(g);float h=h1(i+float(k)*31.);if(h>.965){vec3 f=fract(g)-.5;float r=length(f);c+=mix(vec3(.7,.8,1.),vec3(1.,.85,.7),fract(h*77.))*exp(-r*r*(k==0?120.:60.))*(h-.965)*26.;}}return c;}
void main(){vec2 u=(gl_FragCoord.xy-.5*res)/foc;vec3 d=normalize(X*u.x+Y*u.y-Z);float px=1./foc;
 vec3 c=stars(normalize(X*(gl_FragCoord.x-.5*res.x)/foc0+Y*(gl_FragCoord.y-.5*res.y)/foc0-Z));float sd=dot(d,sun);c+=sn*vec3(1.,.93,.8)*(smoothstep(.99994,.99998,sd)*3.+pow(max(sd,0.),900.)*.55+pow(max(sd,0.),40.)*.05);
 if(mr>0.){vec3 mo=C-mp;vec2 m=sph(mo,d,mr);if(m.x<1e8&&m.x>0.){vec3 n=(mo+d*m.x)/mr;float t=.62+.38*smoothstep(.38,.6,ns(n*2.3+4.))+.12*ns(n*14.)-.1*step(.8,ns(n*9.));c=vec3(.93,.91,.87)*t*(max(dot(n,sun),0.)*1.15+.012);}}
 float b=-dot(C,d),q=length(C+d*b);vec2 e=sph(C,d,1.);
 float lim=q-1.,li=max(lim,0.);vec3 pn=normalize(C+d*b);float dl=smoothstep(-.35,.45,dot(pn,sun));
 if(b>0.&&lim>-3.*b*px)c+=mix(vec3(.03,.07,.16)*.5,vec3(.24,.55,1.),dl)*(exp(-li*42.)*.95+exp(-li*11.)*.16)+vec3(1.,.42,.15)*exp(-li*60.)*exp(-pow(dot(pn,sun)*6.,2.))*.6;
 float a=b>0.?1.-smoothstep(1.-b*px,1.+b*px*.2,q):0.;
 if(a>0.){float th=e.x<1e8?e.x:b;vec3 n=normalize(C+d*th);float cs=max(dot(n,-d),.04);
  vec2 uv=vec2(atan(-n.z,n.x)/6.2831853+.5,.5-asin(clamp(n.y,-1.,1.))/3.1415927);float lod=max(0.,log2(th*px/sqrt(cs)/6.2831853*4096.)-.35);
  vec3 D=textureLod(day,uv,lod).rgb;vec3 N=textureLod(nb,uv,lod).rgb;D=pow(D,vec3(1.05))*vec3(1.12,1.1,1.05);
  float l=dot(n,sun),dy=smoothstep(-.1,.22,l);vec3 Ds=textureLod(day,uv,max(lod,3.)).rgb;float sea=smoothstep(.03,.16,Ds.b-Ds.r)*(1.-smoothstep(.25,.5,Ds.r));
  vec3 g=D*(.12+1.1*pow(max(l,0.),.75))*dy+D*vec3(.05,.075,.14)*(1.-dy)+vec3(.004,.008,.018);
  g+=vec3(1.,.4,.14)*exp(-pow((l+.01)*22.,2.))*.045;float gw=.5*th*px;g+=grey*(vec3(1.,.62,.2)*(exp(-pow(l/(.0025+gw),2.))*.6+smoothstep(-.21,-.2,l)*(1.-smoothstep(-.005,0.,l))*.09));
  if(grid>0.){vec2 ga=vec2(degrees(atan(-n.z,n.x))/20.,degrees(asin(n.y))/10.),gd=abs(fract(ga+.5)-.5)*vec2(20.*max(cos(asin(n.y)),.05),10.);float gp=degrees(th*px)*.9/sqrt(cs);g+=vec3(.45,.65,.85)*.3*max(1.-smoothstep(0.,gp,gd.x),1.-smoothstep(0.,gp,gd.y));}
  vec3 hv=normalize(sun-d);g+=vec3(1.,.88,.7)*pow(max(dot(n,hv),0.),140.)*sea*dy*.22;
  float ci=smoothstep(.09,.75,N.r);g+=vec3(1.,.72,.36)*ci*1.7*lights*(1.-smoothstep(-.16,.02,l));
  g+=vec3(.55,.75,.9)*N.g*brd*mix(.16,.1,dy);
  float dq=acos(clamp(dot(n,Q),-1.,1.)),an=mod(atan(dot(n,Qe),dot(n,Qn)),6.2831853)/6.2831853*48.;int i0=int(an)%48,i1=(i0+1)%48;float fa=smoothstep(0.,1.,fract(an));
  for(int k=0;k<nr;k++){float rr=mix(reach[k*48+i0],reach[k*48+i1],fa);float ins=1.-smoothstep(rr-.004,rr+.004,dq),ed=exp(-pow((dq-rr)/(.0035+th*px*1.2),2.)),wv=exp(-pow((dq-mod(T*.22+float(k)*.5,3.))/.03,2.))*ins;
   g+=bc[k]*(ins*(.03+.05*dq/max(rr,.05))+ed*.65+wv*.13);}
  float fr=pow(1.-cs,3.);g=mix(g,mix(vec3(.02,.04,.09),vec3(.3,.58,1.),dl),fr*.62);
  c=mix(c,g,a);}
 if(aon>0.){vec2 s=sph(C,d,1.075);if(s.x<1e8&&s.y>0.){float st=max(s.x,0.),en=e.x<1e8&&e.x>0.?e.x:s.y;float len=en-st;vec3 au=vec3(0);float j=fract(sin(dot(gl_FragCoord.xy,vec2(12.9,78.2)))*43758.5);
  vec3 mp0=vec3(.0479,.9869,.1542),ex=normalize(cross(mp0,vec3(0,0,1))),ey=cross(mp0,ex);
  for(int k=0;k<18;k++){vec3 p=C+d*(st+len*(float(k)+.5+(j-.5)*.6)/18.);float r=length(p);vec3 n=p/r;
   float P=textureLod(aur,vec2(atan(-n.z,n.x)/6.2831853,asin(clamp(n.y,-1.,1.))/3.1415927+.5),0.).r;if(P<.03)continue;
   float ng=1.-smoothstep(-.25,.12,dot(n,sun));if(ng<=0.)continue;float co=acos(clamp(abs(dot(n,mp0)),0.,1.)),ml=atan(dot(n,ey),dot(n,ex));vec2 cr=vec2(cos(ml),sin(ml));
   float rg=1.-abs(2.*ns(vec3(cr*3.5,co*34.+T*.05))-1.),cu=pow(rg,7.)*(.35+.9*ns(vec3(cr*60.,T*.6)));float hh=(r-1.)/.075,pr=smoothstep(.1,.22,hh)*exp(-max(hh-.22,0.)*4.2);
   au+=mix(vec3(.12,1.,.5),vec3(.75,.2,.85),smoothstep(.25,.85,hh))*(cu*2.2+.22)*pr*pow(P,.7)*ng;}
  c+=au*min(len,.35)*1.7;}}
 c=1.-exp(-c*1.35);o=vec4(pow(c,vec3(.93)),1.);}`;
const PROJ=`vec4 pj(vec3 p){vec3 q=p-C;vec3 v=vec3(dot(q,X),dot(q,Y),dot(q,Z));return vec4(v.x*foc*2./res.x,v.y*foc*2./res.y,0.,-v.z);}
float hid(vec3 p){vec3 d=p-C;float L=length(d);d/=L;float b=-dot(C,d);if(b<0.||b>L)return 1.;return smoothstep(.985,1.004,length(C+d*b));}`;
const VA=`layout(location=0)in vec3 A;layout(location=1)in vec3 B;layout(location=2)in vec4 K;out vec4 k;out vec3 w;out vec2 br;`+PROJ+`uniform float wd,hg;
vec3 at(float t){float g=acos(clamp(dot(A,B),-1.,1.));vec3 n=(sin((1.-t)*g)*A+sin(t*g)*B)/max(sin(g),1e-4);return normalize(n)*(1.003+.62*pow(g/3.1416,1.15)*4.*t*(1.-t)*hg);}
void main(){float t=float(gl_VertexID/2)/63.,s=float(gl_VertexID%2)*2.-1.;vec3 p=at(t);vec4 a=pj(p),b=pj(at(min(t+.01,1.01)));vec2 e=normalize((b.xy/b.w-a.xy/a.w)*res+1e-5);a.xy+=vec2(-e.y,e.x)*s*wd/res*a.w;gl_Position=a;
 int c=int(K.x);k=vec4(vec3(c>>16&255,c>>8&255,c&255)/255.,K.y);br=K.zw;w=vec3(t,s,hid(p));}`;
const FA=`in vec4 k;in vec3 w;in vec2 br;out vec4 o;uniform float mv;void main(){float h=fract(T*.16*mv+k.a),x=w.x-h*1.35;float tl=x<0.?exp(x*7.):0.,hd=exp(-x*x*3500.);float ed=1.-abs(w.y);float i=(.3+tl*1.25)*smoothstep(0.,.55,ed)*.8+hd*1.5*ed;if(w.z<.01||br.y>0.&&w.x>br.y)discard;vec3 c=mix(k.rgb,vec3(1),clamp(hd*.8,0.,1.));o=vec4(c*i*w.z*br.x,1.);}`;
const VP=`layout(location=0)in vec3 A;layout(location=1)in vec4 K;out vec4 k;`+PROJ+`void main(){gl_Position=pj(A*1.004);gl_PointSize=K.y;int c=int(K.x);k=vec4(vec3(c>>16&255,c>>8&255,c&255)/255.,hid(A*1.004));}`;
const FP=`in vec4 k;out vec4 o;void main(){float r=length(gl_PointCoord-.5)*2.;float a=smoothstep(.36,.26,r)+.45*exp(-r*r*5.)*(1.-r);if(r>1.||k.a<.05)discard;o=vec4(mix(k.rgb,vec3(1),smoothstep(.3,.1,r))*a*k.a,1.);}`;
const pq=prog(VQ,FQ),pa=prog(VA,FA),pp=prog(VP,FP);
const texture=(unit,wrap)=>{gl.activeTexture(gl.TEXTURE0+unit);gl.bindTexture(gl.TEXTURE_2D,gl.createTexture());gl.texParameteri(gl.TEXTURE_2D,gl.TEXTURE_WRAP_S,wrap);gl.texParameteri(gl.TEXTURE_2D,gl.TEXTURE_WRAP_T,gl.CLAMP_TO_EDGE)};
tex.forEach((im,i)=>{texture(i,gl.REPEAT);gl.texImage2D(gl.TEXTURE_2D,0,gl.RGBA,gl.RGBA,gl.UNSIGNED_BYTE,im);gl.generateMipmap(gl.TEXTURE_2D);gl.texParameteri(gl.TEXTURE_2D,gl.TEXTURE_MIN_FILTER,gl.LINEAR_MIPMAP_LINEAR)});
texture(2,gl.REPEAT);gl.texParameteri(gl.TEXTURE_2D,gl.TEXTURE_MIN_FILTER,gl.LINEAR);
const aurora=b=>{gl.activeTexture(gl.TEXTURE2);gl.pixelStorei(gl.UNPACK_ALIGNMENT,1);gl.texImage2D(gl.TEXTURE_2D,0,gl.R8,360,181,0,gl.RED,gl.UNSIGNED_BYTE,b.map(x=>Math.min(255,x*2.55)))};aurora(new Uint8Array(360*181));
const vao=(l,st,div)=>{const buf=gl.createBuffer(),v=gl.createVertexArray();gl.bindVertexArray(v);gl.bindBuffer(gl.ARRAY_BUFFER,buf);let o=0;l.forEach((n,i)=>{gl.enableVertexAttribArray(i);gl.vertexAttribPointer(i,n,gl.FLOAT,false,st*4,o*4);if(div)gl.vertexAttribDivisor(i,1);o+=n});
 return {v,n:0,set(a){this.n=a.length/st;gl.bindBuffer(gl.ARRAY_BUFFER,buf);gl.bufferData(gl.ARRAY_BUFFER,new Float32Array(a),gl.DYNAMIC_DRAW)}}};
const arcs=vao([3,3,4],10,1),dots=vao([3,4],7,0);
// v: kamera {C,X,Y,Z,foc,foc0}, sun, moon {p,r}, Q (mój dom) z Qn/Qe, bc (3 kolory zasięgu), reach, nr, opcje o, wd, hg, move
function draw(v){
 const setU=p=>{gl.useProgram(p.p);for(const k of "CXYZ")gl.uniform3fv(p.u(k),v[k]);gl.uniform3fv(p.u("sun"),v.sun);gl.uniform2f(p.u("res"),cv.width,cv.height);gl.uniform1f(p.u("T"),v.T);gl.uniform1f(p.u("foc"),v.foc)};
 gl.viewport(0,0,cv.width,cv.height);gl.disable(gl.BLEND);setU(pq);const f=(n,x)=>gl.uniform1f(pq.u(n),x);["day","nb","aur"].forEach((n,i)=>gl.uniform1i(pq.u(n),i));
 gl.uniform3fv(pq.u("mp"),v.moon.p);f("mr",v.o.moon?v.moon.r:0);f("sn",+v.o.sun);f("aon",+v.o.aur);f("lights",+v.o.lights);f("brd",+v.o.brd);f("grid",+v.o.grid);f("grey",+v.o.grey);f("foc0",v.foc0);
 gl.uniform1fv(pq.u("reach"),v.reach);gl.uniform1i(pq.u("nr"),v.nr);for(const k of ["Q","Qn","Qe","bc"])gl.uniform3fv(pq.u(k),v[k]);
 gl.bindVertexArray(null);gl.drawArrays(gl.TRIANGLES,0,3);gl.enable(gl.BLEND);gl.blendFunc(gl.ONE,gl.ONE_MINUS_SRC_COLOR);
 setU(pa);gl.uniform1f(pa.u("wd"),v.wd);gl.uniform1f(pa.u("hg"),v.hg);gl.uniform1f(pa.u("mv"),v.move);gl.bindVertexArray(arcs.v);gl.drawArraysInstanced(gl.TRIANGLE_STRIP,0,128,arcs.n);
 setU(pp);gl.bindVertexArray(dots.v);gl.drawArrays(gl.POINTS,0,dots.n)}
return {draw,arcs,dots,aurora}}
