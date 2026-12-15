from pathlib import Path
from functools import lru_cache
from math import sin,cos,pi,exp,sqrt
import sys, time, av, skia as sk, glcontext
import numpy as np

folder=Path(__file__).resolve().parent
FPS=60
times=[0,7.5,17.5,27.5,37.5,46,57,65,72.5,82,88,96]
chapters=['AI Agent 操作服务器','CLI 与 SSH 分工','保存测试机连接','向 Agent 提问','调用 sshctl','opsbox 中转','服务器执行命令','结果返回对话','私钥加密保存在本机','大模型能看到什么','opsbox']
bg='#071020'; white='#f5f8ff'; aqua='#65f0df'; blue='#82bbff'; ash='#b6c7df'; dim='#8195b4'
coral='#ff916a'; gold='#ffd481'; edge='#34425b'; panel='#121c30'; green='#83edbd'
R=sk.Rect.MakeXYWH
linear=sk.SamplingOptions(sk.FilterMode.kLinear)
@lru_cache(None)
def integer(col):return int(col[1:],16)
def color(col,opacity=1):return integer(col)|(round(255*clamp(opacity))<<24)
def clamp(x):return min(1,max(0,x))
def ramp(t,a,b):return clamp((t-a)/(b-a))
def ease(t,a,b):
    u=ramp(t,a,b);return u*u*u*(10+u*(-15+6*u))
def out(t,a,b):return 1-(1-ramp(t,a,b))**4
def spring(t,a,d=.85):
    k=ramp(t,a,a+d);return 1-(1-k)**3*cos(7*k)
def pulse(t,a,d=.45):return sin(pi*ramp(t,a,a+d))**2
def interp(a,b,p):return a+(b-a)*p
def pen(col,a=1,w=0):
    p=sk.Paint(AntiAlias=True,Color=color(col,a))
    if w:p.setStyle(sk.Paint.kStroke_Style);p.setStrokeWidth(w);p.setStrokeCap(sk.Paint.kRound_Cap);p.setStrokeJoin(sk.Paint.kRound_Join)
    return p
def rect(x,y,w,h,r,col,a=1,stroke=0):
    if a>0 and w>0 and h>0:c.drawRoundRect(R(x,y,w,h),r,r,pen(col,a,stroke))
def dot(x,y,r,col,a=1,stroke=0):
    if a>0 and r>0:c.drawCircle(x,y,r,pen(col,a,stroke))
def line(x,y,u,v,col,a=1,w=2):c.drawLine(x,y,u,v,pen(col,a,w))
def grad(x,y,w,h,r,cols,angle=1,a=1):
    paint=sk.Paint(AntiAlias=True);paint.setShader(sk.GradientShader.MakeLinear([(x,y),(x+w*angle,y+h)],[color(s,a) for s in cols]));c.drawRoundRect(R(x,y,w,h),r,r,paint)
def halo(x,y,r,col,a):
    if a<=0:return
    p=sk.Paint();p.setShader(sk.GradientShader.MakeRadial((x,y),r,[color(col,a),color(col,a*.4),color(col,0)],[0,.48,1]));c.drawRect(R(x-r,y-r,2*r,2*r),p)

vf=sk.Typeface.MakeFromFile('C:/Windows/Fonts/NotoSansSC-VF.ttf')
@lru_cache(None)
def face(w):
    if w=='mono':return sk.Typeface.MakeFromFile('C:/Windows/Fonts/consola.ttf')
    if w=='num':return sk.Typeface.MakeFromFile('C:/Windows/Fonts/segoeuib.ttf')
    v=sk.FontArguments.VariationPosition
    coords=v.Coordinates([v.Coordinate(0x77676874,w)])
    return vf.makeClone(sk.FontArguments().setVariationDesignPosition(v(coords)))
@lru_cache(None)
def font(sz,w):
    f=sk.Font(face(w),sz);f.setSubpixel(True);f.setHinting(sk.FontHinting.kNone);f.setLinearMetrics(True);f.setEdging(sk.Font.Edging.kAntiAlias);return f
@lru_cache(4000)
def width(s,sz,w):
    f=font(sz,w);assert 0 not in f.textToGlyphs(s),(s,w)
    return f.measureText(s)
def text(s,x,y,sz,col=white,w=500,a=1,align=0,limit=1900):
    if not s or a<=0:return 0
    l=width(s,sz,w)
    if l>limit:sz=round(sz*limit/l,2);l=width(s,sz,w)
    x-=l*align
    if check and (l+x>1922 or x<-1920):issues.add((s,round(x),round(l)))
    c.drawString(s,x,y,font(sz,w),pen(col,a));return l
def center(s,x,y,sz,col=white,w=500,a=1,limit=1800):return text(s,x,y,sz,col,w,a,.5,limit)
def save(x,y,s=1,angle=0):
    c.save();c.translate(x,y);c.scale(s,s);c.rotate(angle)
def done():c.restore()
def clip(x,y,w,h,r):c.clipRRect(sk.RRect.MakeRectXY(R(x,y,w,h),r,r),doAntiAlias=True)
def image(pic,x,y,w,h,a=1,src=None):
    if a<=0:return
    p=sk.Paint(Alphaf=clamp(a))
    if src is not None:c.drawImageRect(pic,R(*(v*2 for v in src)),R(x,y,w,h),linear,p)
    else:c.drawImageRect(pic,R(x,y,w,h),linear,p)
logo=sk.Image.open('build/logo.png')
def mark(x,y,s,a=1):
    c.save();clip(x,y,s,s,s*.21);image(logo,x,y,s,s,a);done()
def checkmark(x,y,r,t,col=aqua):
    p=clamp(t*3);q=clamp((t-1/3)*1.5)
    if p:line(x-r*.79,y,x-r*.79+p*r*.55,y+r*.54*p,col,1,r*.21)
    if q:line(x-r*.24,y+r*.54,x-r*.24+q*r*1.08,y+r*.54-q*r*1.15,col,1,r*.21)
def card(x,y,w,h,r=20,col='#121b2b',a=1):
    for k in range(1,10):
        j=k*3;rect(x-j,y-j+k*2.7,w+j*2,h+j*2,r+j,'#010511',.06*a*(1-k/12))
    rect(x,y,w,h,r,col,a);rect(x,y,w,h,r,'#dae8ff',.235*a,1.4)

def stage(t,func,sz=1092,x=1266,y=535):
    k=out(t,0,.85)
    save(x,y+52*(1-k),sz/1920*(.953+.047*k));c.translate(-960,-540)
    card(0,0,1920,1080,35,'#10151f');c.save();clip(0,0,1920,1080,35);func();done()
    rect(0,0,1920,1080,35,'#e4efff',.34,2);done()
def highlight(x,y,w,h,p,col=aqua,r=15):
    rect(x,y,w,h,r,col,.105*p);rect(x,y,w,h,r,col,p,3.6)
def cursor(t,x,y,at,dx=-240,dy=140):
    p=ease(t,at-.98,at-.09);k=out(t,at-1.08,at-.81)*(1-ease(t,at+.12,at+.7))
    if not k:return
    r=out(t,at,at+.68);dot(x,y,80*r,aqua,.86*(1-r),4)
    save(x+dx*(1-p),y+dy*(1-p)+40*sin(p*pi),k*(1-.21*pulse(t,at-.12,.28)))
    path=sk.Path();path.moveTo(0,0)
    for loc in [(7,58),(21,43),(35,70),(47,63),(34,37),(56,35)]:path.lineTo(*loc)
    path.close();c.drawPath(path,pen(white));c.drawPath(path,pen('#111932',1,4));done()
def typing(t,at,d,s,x,y,size=42):
    u=ramp(t,at,at+d);pos=text(s[:int(u*len(s))],x,y,size,white,540)
    if t>=at:rect(x+pos+6,y-size*.86,4,size*1.06,1,aqua,1 if u<1 else .5+.5*cos(8*(t-at-d)))

def chatbar(w):
    rect(0,0,w,82,0,'#191d28');rect(35,25,32,32,3,ash,1,4);rect(46,37,16,20,0,ash)
    text('OpenCode',88,54,34,white,'num');line(0,81,w,81,edge)
    for i in range(3):dot(w-106+25*i,43,6,dim)
def send(x,y,p):
    save(x,y,1-.24*p);dot(0,0,33,aqua);line(0,-15,0,15,bg,1,4);line(-14,-1,0,-15,bg,1,4);line(14,-1,0,-15,bg,1,4);done()

# Full-bleed Magpie plates. Motion is framed around each subject, not the canvas centre.
ice='#76d6ff';frost='#c4d6eb';mint='#7bf3d2';black='#020815';honey='#ffce77'
pics={};issues=set();check='--check' in sys.argv
def plate(name,scale=1,ax=960,ay=540,px=0,py=0,alpha=1):
    x=(1-scale)*ax+px;y=(1-scale)*ay+py
    image(pics[name],x,y,1920*scale,1080*scale,alpha)
def shade(x,y,u,v,col,stops):
    p=sk.Paint();p.setShader(sk.GradientShader.MakeLinear([(x,y),(u,v)],[color(col,a) for z,a in stops],[z for z,a in stops]));c.drawRect(R(0,0,1920,1080),p)
def brand(t,caption='',a=1):
    mark(122,83,58,a);text('opsbox',198,128,46,white,'num',a)
    if caption:
        line(404,97,404,132,ash,.42*a,2);text(caption,437,126,29,frost,540,a)
def rise(s,x,y,sz,w,col,t,start,limit=1750,align=0,d=.88):
    p=out(t,start,start+d);return text(s,x,y+28*(1-p),sz,col,w,p,align,limit)
def middle(s,y,sz,t,start=0,col=white,w=730,limit=1630):return rise(s,960,y,sz,w,col,t,start,limit,.5)
def flare(x,y,t,q=.8,col=ice):
    if q<=.001:return
    halo(x,y,99,col,.31*q);halo(x,y,26,white,.6*q)
    save(x,y);c.scale(1,.045);halo(0,0,175,col,.78*q);done()
    dot(x,y,3.2,white,.84*q)
def hero(key,t,L,delta=.045):
    f=t/L;z=1.015+delta*f+.04*exp(-2.6*t)
    ox,oy={'pilot':(1364,470),'vault':(1428,510),'server':(1373,528),'core':(1386,497)}[key]
    dy=12*sin(1.38*t) if key=='pilot' else -11*f
    plate(key,z,ox,oy,0,dy)
    shade(0,0,1000,0,black,[(0,.43),(.7,.32),(1,0)])
    save(ox,oy+dy,z);c.translate(-ox,-oy)
    if key=='pilot':
        for x,y in [(1187,443),(1393,405)]:halo(x,y,99,ice,.12+.09*sin(3*t))
        flare(1110+ease(t,.3,5.8)*615,893,t,pulse(t,0,5.9))
    if key=='server':
        for i in range(3):
            for j in range(3):halo(984+22*j,420+i*105,21,ice,.55*(.5+.5*cos(t*7+i*2+j*6)))
    if key=='vault':
        halo(1420,517,460,honey,.055+.055*sin(2.2*t));flare(1104+out(t,.68,3.1)*460,218,t,pulse(t,.65,2.51),honey)
        flare(1533,778,t,pulse(t,4.61,3.65),ice)
    if key=='core':
        flare(1107+478*ramp(t,0,3.8),236-14*ramp(t,0,3.8),t,pulse(t,0,3.8));halo(1370,516,452,ice,.04+.04*sin(1.8*t))
    done()
def caption(s,t,start,stop,y=927,col=frost):
    a=out(t,start,start+.55)*(1-ease(t,stop-.31,stop));center(s,960,y+(1-a)*12,42,col,535,a,1650)

def start(t):
    hero('pilot',t,7.5);brand(t)
    rise('让 AI Agent',118,403,105,795,white,t,-1)
    rise('用 CLI 操作服务器',116,544,98,820,ice,t,-.28,850)
    q=out(t,3.19,4.36);line(124,648,124+74*q,648,honey,q,5)
    rise('需要把私钥交给大模型吗？',122,748,53,570,white,t,3.45,814)

def path(x1,x2,y,t,at,d,col,label,opacity=1):
    # The two links have independent speeds. Each has a directional head and tail.
    sign=1 if x2>x1 else -1
    u=out(t,at,at+.8);v=ramp(t,at+.35,at+d)
    if not u:return
    x=interp(x1,x2,u);a=opacity*u
    line(x1,y,x,y,col,a*.51,2.4)
    for s in (-1,1):line(x-sign*14,y+11*s,x,y,col,a,.25+3.2*u)
    center(label,(x1+x2)/2,y-40,40,col,665,a,abs(x1-x2)+15)
    if 0<v<1:
        q=sin(v*pi)**.43;head=interp(x1,x2,v)
        for i in range(28):
            if i*3>abs(x1-head):break
            dot(head-sign*3*i,y,6.7-i*.18,col,q*(1-i/28))
        dot(head,y,8,white,q);flare(head,y,t,q,col)
    halo(x2,y,106,col,.35*pulse(t,at+d-.27,.95))
def route(t,mode):
    zoom=1.006+.030*(1-ease(t,0,2.2))+.009*t/10
    save(960,540,zoom);c.translate(-960,-540);plate('route')
    shade(0,665,0,910,black,[(0,0),(.57,.52),(1,.88)])
    # Keep the labels locked to the three rendered objects.
    for i,(x,label) in enumerate([(337,'AI Agent'),(961,'本机 opsbox'),(1597,'服务器')]):
        z=out(t,.08+i*.12,.81+i*.12)
        center(label,x,766+15*(1-z),45,white,680,z)
    if mode==0:
        path(482,821,566,t,1.08,2.93,ice,'CLI')
        path(1107,1372,566,t,4.43,3.51,ice,'SSH')
        halo(960,563,203,ice,.25*pulse(t,3.38,2.78))
    elif mode==1:
        path(482,821,566,t,.41,2.72,ice,'sshctl')
        path(1107,1372,566,t,6.08,3.43,ice,'SSH')
        halo(959,560,214,ice,.31*pulse(t,2.54,4.76))
        v=out(t,3.04,3.8);center('staging',960,398,47,ice,'mono',v)
        line(960,408,960,438,ice,.8*v,2)
    else:
        path(1372,1107,566,t,.03,1.65,mint,'SSH')
        path(821,482,566,t,1.57,1.66,mint,'CLI')
        for x,k in [(1597,.08),(960,1.59),(330,3.17)]:
            v=out(t,k,k+.44)*(1-ease(t,k+1.18,k+1.58));center('68G',x,389,62,mint,'num',v)
    done()
    if not mode:
        middle('Agent 调用 CLI，opsbox 负责 SSH。',220,76,t,.06)
        caption('CLI 是 Agent 在你电脑上调用的命令行工具。',t,1.08,4.68)
        caption('由 opsbox 连接服务器，私钥留在本机。',t,4.68,10,col=honey)
    elif mode==1:
        middle('命令怎样到达服务器？',218,80,t)
        caption('CLI 把请求交给本机的 opsbox。',t,.23,4.05)
        caption('opsbox 找到名为 staging 的 SSH 连接。',t,4.05,7.28)
        caption('通过这条连接，把命令转发到测试机。',t,7.28,11,col=ice)
    else:middle('查询结果沿原路返回。',212,78,t,0,mint)

def studio(t):
    plate('terminal',1.014+.038*(t/10),1400,820)
    shade(0,562,0,1080,black,[(0,0),(.92,.35),(1,.45)])
    halo(710,345,670,'#1046a3',.16+.036*cos(t))

def connections(saved):
    # Draw both states from the same layout, without baking in a source-video transition.
    base='#121317';surface='#1b1c21';control='#292b32';muted='#a6a9b4'
    rect(0,0,1920,1080,0,base)
    mark(35,21,49);text('opsbox',100,58,38,white,'num')
    text('本地运维工具箱 · SSH / 数据库 / Redis',274,57,28,muted)
    for x,s in [(1315,'设置'),(1468,'AI CLI')]:
        rect(x,17,132,56,23,control);center(s,x+66,56,29,white,590)
    line(1668,46,1696,46,muted,1,3);rect(1748,33,25,25,2,muted,1,2.5)
    line(1828,33,1854,59,muted,1,3);line(1828,59,1854,33,muted,1,3)
    line(0,90,1920,90,control)
    rect(102,122,1716,86,25,surface);rect(109,129,560,72,20,'#333640')
    for i,s in enumerate(['SSH','数据库','Redis']):center(s,389+i*571,178,36,white if not i else muted,620)
    text('连接',119,277,35,white,660);text('日志',248,277,35,muted,525)
    line(102,302,1818,302,control);line(110,302,199,302,ice,1,5)
    text('SSH 管理',108,402,55,white,690)
    text('凭证加密保存在本机，AI 通过 CLI 执行命令、传输文件。',110,464,31,muted,470)
    for x,w,s in [(1170,150,'刷新'),(1340,150,'设置'),(1510,308,'＋ 添加连接')]:
        rect(x,345,w,88,42,'#2669f6' if x==1510 else control);center(s,x+w/2,402,36,white,605)
    rect(102,521,1716,269,27,surface);rect(115,534,1690,72,19,control)
    for x,s in [(149,'连接'),(576,'策略'),(797,'状态'),(981,'主机指纹'),(1281,'更新时间'),(1524,'操作')]:
        text(s,x,582,30,'#c8cbd4',550)
    if saved:
        text('staging',149,677,45,white,'num');text('deploy@staging.example.com:22',149,730,25,muted,'mono')
        for x,w,col,s in [(557,168,ice,'审计放行'),(780,116,mint,'启用')]:
            rect(x,653,w,62,28,col,.13);center(s,x+w/2,695,29,col,600)
        text('未记录',981,697,30,muted);text('刚刚',1281,697,30,muted)
        text('终端    执行命令    编辑',1524,697,27,ice,560,1,0,258)
    else:center('还没有连接。添加一台服务器后，即可在终端操作它。',960,706,34,muted)
    rect(102,836,1716,188,28,surface)
    text('使用说明（人 + AI Agent 协作）',144,909,34,white,580)
    text('在右上角「AI CLI」安装命令行工具，重开终端后，Agent 就能通过 sshctl 操作服务器。',144,974,30,muted,460)

def connect(t):
    studio(t);brand(t,'SSH 连接')
    rise('先把测试机',120,387,78,745,white,t,.32)
    rise('加到 opsbox。',120,492,78,745,white,t,1.09,551)
    rise('给这条连接取个名字',122,634,39,540,frost,t,3.91)
    rise('staging',120,748,95,'num',ice,t,5.11)
    def drawer():
        connections(t>=7.75)
        highlight(1500,335,328,108,pulse(t,.55,1.63),ice,49);cursor(t,1708,394,1.83,-412,300)
        u=ease(t,1.87,2.61)*(1-ease(t,7.56,8.17))
        if u:
            rect(0,0,1920,1080,0,'#02040b',.68*u);save(1920-1098*u,0)
            rect(0,0,1098,1080,0,'#1b1c23');text('添加 SSH 连接',63,109,55,white,730)
            text('凭证加密保存在本机。',66,175,36,frost)
            for j,(s,v) in enumerate([('名称',''),('执行策略','审计放行'),('主机','staging.example.com'),('端口','22'),('用户名','deploy'),('认证方式','私钥')]):
                x=66+519*(j%2);y=254+175*(j//2);w=486 if j%2==0 else 444
                text(s,x,y,35,ash);rect(x,y+20,w,92,17,'#303039')
                if j==0:
                    typing(t,4.35,1.66,'staging',x+22,y+82,47);highlight(x,y+20,w,92,out(t,3.21,4.31),ice)
                else:text(v,x+22,y+80,40,white,550,out(t,1.7+.27*j,2.35+.27*j),0,w-44)
            text('私钥（PEM / OpenSSH 格式）',66,784,34,ash);rect(66,810,964,91,15,'#303039')
            for i in range(12):dot(96+i*30,857,7,honey,out(t,3.44,4))
            text('取消',628,1016,39,ash);rect(776,949,249,99,43,'#246afa');center('保存',900,1016,43,white,610)
            cursor(t,919,1009,7.48,-430,-262);done()
        if t>7.75:highlight(122,617,1676,151,out(t,7.93,8.35),ice)
    stage(t,drawer,1060,1269,508)
    v=out(t,8.16,8.73);checkmark(513,719,26,v,mint)
def question(t,result):
    from relay.voice import lines
    first,second=lines[3][-2:]
    assert first.startswith('使用 sshctl CLI ')
    assert max(width(s,44,540) for s in (first,second))<947
    for i,(s,start,end,y) in enumerate([(first,1.55,3.92,200),(second,3.92,6.27,265)]):
        count=len(s) if result else int(len(s)*ramp(t,start,end))
        x=89
        for a,b,col in ([(0,3,white),(3,13,ice),(13,len(s),white)] if not i else [(0,len(s),white)]):
            x+=text(s[a:min(b,count)],x,y,44,col,540)
        if not result and start<=t and (i or t<end) and t<7.46:
            rect(x+6,y-37,4,45,1,aqua,1 if t<end else .5+.5*cos(8*(t-end)))

def chat(t,result=False):
    studio(t);isa=1 if result else 0
    if result:middle('答案回到了同一个对话里。',219,69,t,-.21)
    else:
        middle('你只管提问。',224,81,t,.03)
        middle('在 opsbox 的「AI CLI」里安装工具，重开终端。',302,37,t,.49,ice,500)
    k=out(t,0,.94);save(960,546+40*(1-k),.952+.048*k);c.translate(-604,-197-45*isa)
    h=398+100*isa
    card(0,0,1208,h,34,'#0d1624');c.save();clip(0,0,1208,h,34);chatbar(1208);done()
    rect(49,125,1110,188,22,'#1b2c45');rect(49,125,1110,188,22,ice,.29,1.55)
    question(t,result)
    if not result:
        a=out(t,7.57,8.23);save(1103,220,1-a);send(0,0,pulse(t,7.26,.36));done()
        for j in range(3):dot(88+23*j,357+4*sin(t*6+j),5,ice,a)
        text('正在调用本机 CLI…',168,370,32,ice,540,a)
    if result:
        a=out(t,.43,1.02);checkmark(80,400,19,a,mint);text('测试机的 /srv 所在分区还剩',125,417,45,white,520,a)
        rise('68G',739,422,72,'num',mint,t,.91);rise('可用空间。',907,417,43,540,white,t,1.15)
    done()
def command(t):
    studio(t)
    middle('Agent 调用本机 CLI',226,79,t)
    middle('这条命令由 Agent 生成。',308,39,t,.48,frost,510)
    s='sshctl exec staging -- df -h /srv';sz=68;left=960-width(s,sz,'mono')/2
    word=ramp(t,.73,2.52);count=int(len(s)*word)
    k=out(t,0,1);x=left-132
    rect(x,412,1920-2*x,165,29,'#091322',.89*k);rect(x,412,1920-2*x,165,29,ice,.33*k,1.8)
    text('$',left-86,518,65,dim,'mono',k)
    for i,(a,b,delay,col,label) in enumerate([(0,6,1.45,ice,'命令行工具'),(6,12,0,frost,''),(12,19,3.21,ice,'SSH 连接名'),(19,23,0,frost,''),(23,len(s),4.84,mint,'服务器执行的命令')]):
        x1=left+width(s[:a],sz,'mono');x2=left+width(s[:b],sz,'mono');cx=(x1+x2)/2
        p=out(t,delay,delay+.62)
        if label:
            line(x1,542,interp(x1,x2,p),542,col,p,3)
            line(cx,542,cx,542+p*98,col,p*.73,2);dot(cx,641,4,col,p)
            center(label,cx,710+17*(1-p),41,col,605,p)
        text(s[a:min(b,count)],x1,518,sz,col if p>.1 else white,'mono')
    rect(left+width(s[:count],sz,'mono')+7,460,5,66,1,ice,(1-ramp(t,2.6,3))*k)
def result(t):
    hero('server',t,8,.027);brand(t,'staging')
    rise('服务器执行查询',119,338,76,740,white,t,.23,750)
    rise('df -h /srv',122,445,63,'mono',ice,t,.82)
    a=out(t,2.42,3.51);line(122,530,122+575*a,530,frost,.27*a,1.5)
    rise('可用空间',122,631,43,550,frost,t,2.83)
    u=ease(t,3.16,4.71);v=out(t,3,3.64)
    text(str(round(68*u))+'G',111,825+15*(1-v),187,mint,'num',v)
    flare(470,771,t,pulse(t,4.23,1.12),mint)
def returned(t):
    if t<3.69:route(t,2)
    else:chat(t-3.69,True)
    rect(0,0,1920,1080,0,black,1-ease(abs(t-3.69),0,.32))
def vault(t):
    hero('vault',t,9.5,.047);brand(t,'本机认证')
    rise('SSH 私钥',117,401,101,795,honey,t,.12)
    rise('留在你的电脑里。',118,533,95,795,white,t,1.14,850)
    rise('opsbox 在本机加密保存私钥，',122,696,45,510,frost,t,2.53)
    rise('并用它完成 SSH 认证。',122,770,45,510,frost,t,4.85)
def privacy(t):
    hero('pilot',t,6,.019);brand(t,'大模型能看到什么？')
    rise('看得到结果。',116,398,83,775,white,t,.22)
    rise('staging    /    68G',122,511,59,'mono',mint,t,.95)
    q=out(t,2.31,2.91);line(120,604,120+718*q,604,ash,.32*q,1.35)
    rise('看不到私钥。',116,766,96,800,honey,t,2.55)
def closing(t):
    hero('core',t,8,.036)
    rise('opsbox',113,339,152,'num',white,t,.04)
    rise('让 AI 操作服务器，',118,515,78,755,white,t,.71,841)
    rise('私钥留在本机。',118,618,78,755,honey,t,1.61,807)
    rise('github.com/Aixbox/opsbox',123,806,49,'mono',ice,t,2.62)
    rise('Windows    /    macOS',124,884,33,520,frost,t,2.97)

scenes=[start,lambda t:route(t,0),connect,chat,command,lambda t:route(t,1),result,returned,vault,privacy,closing]
def draw(f):
    t=f/FPS;idx=next(i for i,end in enumerate(times[1:]) if t<end)
    local=t-times[idx];remain=times[idx+1]-t
    c.clear(color(black));scenes[idx](local)
    # Cut at the crest of a narrow light sweep or dissolve through deep ink.
    edge=min(local if idx else 1,remain)
    if edge<.38 and idx!=10 or idx==10 and local<.38:
        p=1-ease(edge,0,.38);rect(0,0,1920,1080,0,black,p)
        j=idx if local<remain else idx+1
        if j in (1,5,8,10):
            save(960+(-1 if local>=remain else 1)*edge*3400,538);c.scale(1,.072);halo(0,0,796,ice if j!=8 else honey,.37*p);done()
    if idx==10:rect(0,0,1920,1080,0,black,ease(local,7.24,8))

def render():
    global surface,c,gl,gr
    for name in ('pilot','route','terminal','vault','server','core'):
        pics[name]=sk.Image.open(str(folder/'relay'/(name+'.png')))
    scale=.125 if check else 2;w,h=int(1920*scale),int(1080*scale)
    pixels=np.empty((h,w,4),np.uint8)
    gl=glcontext.default_backend()(glversion=330,mode='standalone');gl.__enter__()
    gr=sk.GrDirectContext.MakeGL();gr.setResourceCacheLimit(512*1024**2)
    info=sk.ImageInfo.Make(w,h,sk.ColorType.kBGRA_8888_ColorType,sk.AlphaType.kPremul_AlphaType)
    outbuf=sk.Pixmap(info,pixels,w*4)
    surface=sk.Surface.MakeRenderTarget(gr,sk.Budgeted.kNo,info)
    c=surface.getCanvas();c.scale(scale,scale)
    if check:
        for i in range(0,FPS*times[-1],12):
            draw(i);surface.flushAndSubmit()
        assert not issues,issues
        print('Timing paths, glyphs and label widths OK');return
    marktime=time.perf_counter()
    with av.open(str(folder/'picture.mp4'),'w') as output:
        enc=output.add_stream('h264_nvenc',rate=FPS)
        enc.cctx.width=w;enc.cctx.height=h;enc.cctx.pix_fmt='yuv420p';enc.cctx.bit_rate=7_300_000
        enc.cctx.options={'preset':'p6','rc':'vbr','cq':'20','maxrate':'7920k','bufsize':'13000k','rc-lookahead':'24','bf':'3','spatial-aq':'1','aq-strength':'6'}
        enc.cctx.colorspace=1;enc.cctx.color_trc=1;enc.cctx.color_primaries=1;enc.cctx.color_range=1;enc.cctx.gop_size=150
        convert=av.video.reformatter.VideoReformatter()
        for i in range(FPS*times[-1]):
            draw(i)
            if not surface.readPixels(outbuf):raise RuntimeError('render failed')
            src=av.VideoFrame.from_numpy_buffer(pixels,format='bgra')
            frame=convert.reformat(src,format='yuv420p',dst_colorspace='ITU709',threads=5);frame.pts=i
            for pkt in enc.encode(frame):output.mux(pkt)
            if i%300==299 or i==59:print(f'{i+1} / 5760, {time.perf_counter()-marktime:.1f}s',flush=True)
        for pkt in enc.encode(None):output.mux(pkt)
if __name__=='__main__':render()
