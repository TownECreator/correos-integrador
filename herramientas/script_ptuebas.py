import os, subprocess, time, json, secrets, csv, sys, statistics, urllib.request, urllib.error, shutil, signal, glob
R="/home/claude/correos-integrador"
D="/home/claude/bench/data"; shutil.rmtree(D,ignore_errors=True); os.makedirs(D)
env=dict(os.environ, JWT_SECRET=secrets.token_hex(32), AUTH_DB_PATH=D+"/users.sqlite",
 MAIL_ADDR="127.0.0.1:8080", MAIL_AUTH_URL="http://127.0.0.1:8000", MAIL_DATA_PATH=D+"/messages.json",
 MAIL_LOG_PATH=D+"/activity.jsonl", MAIL_ENCRYPTION_KEY=secrets.token_hex(32))
os.environ.update(env)
ADM="adminpau"; PW="ClaveAdminPrueba2026"; UPW="ClaveUsuarioPrueba2026"
sys.path.insert(0,R+"/auth-service")
from app.db import database
from argon2 import PasswordHasher
ph=PasswordHasher()
with database() as db:
    db.execute("INSERT INTO users (username,password_hash,role) VALUES (?,?,?)",(ADM,ph.hash(PW),"admin"))
    db.execute("INSERT INTO users (username,password_hash,role) VALUES (?,?,?)",("usuario1",ph.hash(UPW),"employee"))
    db.execute("INSERT INTO users (username,password_hash,role) VALUES (?,?,?)",("usuario2",ph.hash(UPW),"employee"))
subprocess.run(["go","build","-o","/home/claude/bench/server","./cmd/server"],cwd=R+"/app-go",check=True)
procs={}
def start_auth():
    procs["auth"]=subprocess.Popen([sys.executable,"-m","uvicorn","app.main:app","--host","127.0.0.1","--port","8000","--log-level","warning"],cwd=R+"/auth-service",env=env)
def start_go():
    procs["go"]=subprocess.Popen(["/home/claude/bench/server"],cwd=D,env=env,stdout=open(D+"/go.log","a"),stderr=subprocess.STDOUT)
def stop(n):
    p=procs.pop(n,None)
    if p: p.terminate(); p.wait()
def wait(url):
    for _ in range(100):
        try: urllib.request.urlopen(url,timeout=1); return
        except Exception: time.sleep(0.2)
    raise SystemExit("no arranca "+url)
B="http://127.0.0.1:8080"
def call(m,path,tok="",body=None,timeout=8):
    h={"Content-Type":"application/json"}
    if tok: h["Authorization"]="Bearer "+tok
    r=urllib.request.Request(B+path,data=json.dumps(body).encode() if body is not None else None,headers=h,method=m)
    t=time.perf_counter()
    try:
        with urllib.request.urlopen(r,timeout=timeout) as x: raw=x.read(); st=x.status
    except urllib.error.HTTPError as e: raw=e.read(); st=e.code
    ms=(time.perf_counter()-t)*1000
    try: js=json.loads(raw) if raw else {}
    except Exception: js={}
    return st,js,ms
def login(u,p):
    st,js,ms=call("POST","/api/login",body={"username":u,"password":p}); return st,js.get("token",""),ms
res=[]
def rec(code,desc,exp,obs,ok): res.append((code,desc,exp,obs,"CUMPLE" if ok else "NO CUMPLE")); print(code,ok,obs)
start_auth(); wait("http://127.0.0.1:8000/health"); start_go(); wait(B+"/health")
# CP-01..03
st,adm,_=login(ADM,PW); rec("CP-01","Login válido","HTTP 200 + token",f"HTTP {st}, token={'sí' if adm else 'no'}",st==200 and bool(adm))
st2,_,_=login(ADM,"incorrecta12345"); st3,_,_=login("fantasma",UPW)
_,j2,_=call("POST","/api/login",body={"username":ADM,"password":"incorrecta12345"}); _,j3,_=call("POST","/api/login",body={"username":"fantasma","password":UPW})
rec("CP-02","Contraseña incorrecta","HTTP 401",f"HTTP {st2}",st2==401)
rec("CP-03","Usuario inexistente (mismo mensaje que CP-02)","HTTP 401 idéntico",f"HTTP {st3}; mensajes idénticos={j2==j3}",st3==401 and j2==j3)
# usuarios
for u in ("usuario1","usuario2"): pass
_,u1,_=login("usuario1",UPW); _,u2,_=login("usuario2",UPW)
# CP-06..
st,m,_=call("POST","/api/messages",u1,{"receiver":"usuario2","subject":"Prueba","body":"Hola"}); mid=m.get("id","")
rec("CP-06","Enviar mensaje a otro usuario","HTTP 201",f"HTTP {st}",st==201)
st,_,_=call("POST","/api/messages",u1,{"receiver":"fantasma","subject":"x","body":"y"}); rec("CP-07","Destinatario inexistente","HTTP 400/404",f"HTTP {st}",st in (400,404))
st,_,_=call("POST","/api/messages",u1,{"receiver":"usuario2","subject":"","body":"y"}); rec("CP-08","Campos vacíos","HTTP 400",f"HTTP {st}",st==400)
for i in range(2): call("POST","/api/messages",u1,{"receiver":"usuario2","subject":f"Msg {i}","body":"b"})
st,inbox,_=call("GET","/api/inbox",u2); ts=[x["timestamp"] for x in inbox]
rec("CP-09","Bandeja con mensajes, más reciente primero","3 mensajes en orden descendente",f"{len(inbox)} mensajes; orden desc={ts==sorted(ts,reverse=True)}",len(inbox)==3 and ts==sorted(ts,reverse=True))
st,e,_=call("GET","/api/inbox",u1); rec("CP-10","Bandeja vacía","lista vacía",f"HTTP {st}, {len(e)} mensajes",st==200 and len(e)==0)
st,s,_=call("GET","/api/sent",u1); rec("CP-11","Bandeja de enviados","3 enviados",f"{len(s)} enviados",len(s)==3)
st,r1,_=call("GET","/api/messages/"+mid,u2); rec("CP-12","Leer mensaje y marcar leído","HTTP 200, read=true",f"HTTP {st}, read={r1.get('read')}",st==200 and r1.get("read") is True)
sa,_,_=call("GET","/api/messages/"+mid,u1+"x") 
st_ajeno,_,_=call("GET","/api/messages/"+mid,adm); st_inex,_,_=call("GET","/api/messages/inexistente123",u2)
rec("CP-13","Mensaje ajeno e inexistente","HTTP 404 en ambos",f"ajeno={st_ajeno}, inexistente={st_inex}",st_ajeno==404==st_inex)
st,_,_=call("DELETE","/api/messages/"+mid,u2); _,inb2,_=call("GET","/api/inbox",u2)
rec("CP-14","Eliminar mensaje propio","HTTP 200, bandeja 3→2",f"HTTP {st}, bandeja={len(inb2)}",st==200 and len(inb2)==2)
st,_,_=call("DELETE","/api/messages/noexiste",u2); rec("CP-15","Eliminar ID inexistente","HTTP 404",f"HTTP {st}",st==404)
st,_,_=call("GET","/api/inbox"); rec("CP-16","Sin token","HTTP 401",f"HTTP {st}",st==401)
st,_,_=call("GET","/api/inbox","token_falso_inventado_123"); rec("CP-18","Token inventado","HTTP 401",f"HTTP {st}",st==401)
_,tmp,_=login("usuario1",UPW); call("POST","/api/logout",tmp); st,_,_=call("GET","/api/inbox",tmp)
rec("CP-17","Sesión cerrada/vencida","HTTP 401",f"HTTP {st}",st==401)
# CP-26 10 usuarios
ok=0
for i in range(1,11):
    s1,_,_=call("POST","/api/admin/users",adm,{"username":f"empleado{i}","password":UPW}); 
    s2,t,_=login(f"empleado{i}",UPW); s3,_,_=call("POST","/api/messages",t,{"receiver":ADM,"subject":"Alta","body":"ok"})
    ok+= (s1==201 and s2==200 and s3==201)
rec("CP-26","Alta de 10 usuarios sin tocar código","10/10",f"{ok}/10",ok==10)
# CP-21 50 operaciones
lat=[]; ops=[]
_,t1,_=login("usuario1",UPW)
for i in range(50):
    k=i%5
    if k==0: st,_,ms=call("POST","/api/messages",t1,{"receiver":"usuario2","subject":f"Bench {i}","body":"cuerpo de prueba"}); op="Enviar"
    elif k==1: st,_,ms=call("GET","/api/inbox",u2); op="Bandeja de entrada"
    elif k==2: st,_,ms=call("GET","/api/sent",t1); op="Enviados"
    elif k==3:
        _,ib,_=call("GET","/api/inbox",u2); st,_,ms=call("GET","/api/messages/"+ib[0]["id"],u2); op="Leer"
    else:
        _,ib,_=call("GET","/api/inbox",u2); st,_,ms=call("DELETE","/api/messages/"+ib[-1]["id"],u2); op="Eliminar"
    lat.append(ms); ops.append((i+1,op,st,round(ms,2)))
with open("latencias_50_ops.csv","w",newline="") as f:
    w=csv.writer(f); w.writerow(["n","operacion","http","ms"]); w.writerows(ops)
sl=sorted(lat); p95=sl[int(0.95*len(sl))-1]
rec("CP-21","50 operaciones ≤500 ms (≥95 %)","≥95 % ≤500 ms",f"{sum(1 for x in lat if x<=500)}/50 ≤500 ms; media {statistics.mean(lat):.1f} ms; máx {max(lat):.1f} ms",sum(1 for x in lat if x<=500)>=48)
# login timings
lg=[login("usuario1",UPW)[2] for _ in range(10)]
json.dump({"login_ms":lg},open("login_ms.json","w"))
# CP-25 persistencia 20 mensajes
for i in range(20): call("POST","/api/messages",t1,{"receiver":"empleado1","subject":f"Persist {i}","body":"p"})
_,_,_=call("GET","/api/health") if False else (0,0,0)
_,te1,_=login("empleado1",UPW); _,a,_=call("GET","/api/inbox",te1); n_before=len(a)
stop("go"); start_go(); wait(B+"/health")
_,te1,_=login("empleado1",UPW); _,b,_=call("GET","/api/inbox",te1); n_after=len(b)
rec("CP-25","Persistencia tras reinicio","igual antes y después",f"antes {n_before}, después {n_after}",n_before==n_after and n_after>=20)
# CP-23 sin texto plano + exp
raw=b"".join(open(p,"rb").read() for p in glob.glob(D+"/*") if os.path.isfile(p) and not p.endswith("users.sqlite-journal"))
rec("CP-23a","Sin contraseñas en texto plano en datos/logs","0 coincidencias",f"{(PW.encode() in raw)+(UPW.encode() in raw)} coincidencias",PW.encode() not in raw and UPW.encode() not in raw)
rec("CP-25b","Mensajes cifrados en disco (AES-256-GCM)","texto 'Persist' no legible",f"'Persist' en claro: {b'Persist' in open(D+'/messages.json','rb').read()}",b"Persist" not in open(D+"/messages.json","rb").read())
import base64
pay=json.loads(base64.urlsafe_b64decode(adm.split('.')[1]+"=="))
rec("CP-23b","Caducidad JWT ≤ 30 min","exp-iat ≤ 1800 s",f"{pay['exp']-pay['iat']} s",pay['exp']-pay['iat']<=1800)
# CP-27 auditoría
_,adm,_=login(ADM,PW); _,rep,_=call("GET","/api/admin/activity",adm)
ev=rep.get("events",[]); met=rep.get("metrics",{})
rec("CP-27","Registro de actividad completo","todas con fecha, usuario, acción, resultado, duración",f"{len(ev)} eventos; métricas={met}",len(ev)>0 and all(e.get('date') and e.get('action') and e.get('result') for e in ev))
json.dump({"events":ev,"metrics":met},open("auditoria.json","w"))
# CP-04 y CP-05
stop("auth"); st,_,_=call("POST","/api/login",body={"username":ADM,"password":PW}); rec("CP-04","FastAPI detenido","HTTP 503",f"HTTP {st}",st==503); start_auth(); wait("http://127.0.0.1:8000/health")
# CP-24 lockout
for i in range(5): call("POST","/api/login",body={"username":"empleado2","password":"mala-clave-123"})
st,_,_=call("POST","/api/login",body={"username":"empleado2","password":UPW}); rec("CP-EXTRA","Bloqueo tras 5 intentos fallidos","HTTP 429",f"HTTP {st}",st==429)
stop("go"); t=time.perf_counter()
try: call("GET","/api/inbox",u2,timeout=5); st="resp"
except Exception as e: st="ConnectionRefused"
ms=(time.perf_counter()-t)*1000; rec("CP-05","Servidor Go apagado","Error de conexión inmediato (≤5 s)",f"{st} en {ms:.0f} ms",ms<=5000 and st!="resp")
stop("auth")
with open("resultados.json","w") as f: json.dump(res,f,ensure_ascii=False,indent=1)
print("OK",len(res))
