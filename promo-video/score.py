"""Original 96 bpm score, UI Foley and stereo mix for the opsbox short."""
import numpy as np
from scipy import signal
from scipy.io.wavfile import write
from pathlib import Path

SR=48000
beat=.625
length=96
rng=np.random.default_rng(3256)
mix=np.zeros((SR*length,2))
tau=np.pi*2
def hz(n): return 440*2**((n-69)/12)
def time(d): return np.arange(round(d*SR))/SR
def put(at,wave,pan=0):
    i=round(at*SR)
    dest=mix[i:i+len(wave)]
    dest+=wave[:len(dest),None]*np.sqrt([1-pan,1+pan])
def env(t,a,r):
    return np.minimum(1,t/a)*np.minimum(1,(t[-1]-t)/r)
def noise(t,freqs):
    b=signal.butter(2,freqs,'bandpass',fs=SR,output='sos')
    x=signal.sosfilt(b,rng.normal(size=len(t)))
    return x/x.std()
def note(at,n,d,vol,pan=0,kind='keys'):
    t=time(d); w=hz(n)*tau*t
    if kind=='pad':
        y=np.sin(w+.28*np.sin(2*w))+.47*np.sin(w*1.003)+.4*np.sin(w*.997)
        y*=env(t,.62,1.2)
    elif kind=='bass':
        y=np.tanh(1.4*np.sin(w)+.26*np.sin(2*w)+.1*np.sin(3*w))*env(t,.028,.14)*np.exp(-1.6*t)
    elif kind=='bell':
        y=np.sin(w+.6*np.exp(-18*t)*np.sin(2.008*w))+.18*np.sin(2*w)+.07*np.sin(3.99*w)
        y*=env(t,.006,.21)*np.exp(-3.7*t)
    else:
        y=np.sin(w+(.11+.7*np.exp(-12*t))*np.sin(w*1.001))+.19*np.sin(.998*w)+.05*np.sin(3*w)
        y*=env(t,.012,.32)*np.exp(-2.1*t)
    put(at,y*vol,pan)
def kick(at,v):
    t=time(.46)
    put(at,v*np.sin(tau*(50*t+2*(1-np.exp(-48*t))))*np.exp(-10*t)*env(t,.003,.1))
def snap(at,v):
    t=time(.26)
    put(at,v*(.46*noise(t,[1100,7400])+np.sin(tau*t*193))*np.exp(-29*t)*env(t,.002,.06),.12)
def tick(at,v,p):
    t=time(.096)
    put(at,v*noise(t,[7600,14600])*env(t,.002,.02)*np.exp(-53*t),p)

# Dmaj9 / Aadd9 / Bm7 / Gmaj9, with a suspended turn before the reveal.
chords=[(38,54,57,61,64),(33,52,57,59,61),(35,54,57,62,66),
        (31,50,54,57,59),(40,55,59,62,66),(33,52,55,59,62)]
progression=[2,3,0,1,4,5, 0,1,2,3,0,1,2,3,4,5, 3,1,2,0,3,1,2,0, 4,5,3,1,5,0,2,3,0,1,4,5,3,1,0]
for bar,k in enumerate(progression):
    at=bar*4*beat; root,*ch=chords[k]
    sparse=bar in (0,1,2,3,6,7,8,15,16,25,26,27,28,29,30,31,32,33,34,35,36,37,38)
    for j,n in enumerate(ch):
        p=[-.54,.34,-.23,.55][j]
        note(at+j*.021,n,3.21 if bar!=38 else 4.4,.021,p,'pad')
        note(at+j*.018,n,2.25,.043,p)
        if not sparse:note(at+beat*2.51+j*.012,n,1.12,.026,-p)
    note(at,root,1.44,.17,0,'bass')
    if bar>=35: continue
    kick(at,.19 if sparse else .26)
    if not sparse:
        note(at+beat*1.77,root+12,.36,.08,0,'bass')
        note(at+beat*2.5,root,.91,.14,0,'bass')
        kick(at+2.5*beat,.22)
        for b in (1,3):snap(at+b*beat+.014,.061)
        for b in range(8):tick(at+beat*(b/2+.03*(b%2)),.012+.018*(b%2),.32*(-1)**b)
    if bar in (3,5,15,16,25,28):continue
    motif=[[(0,2),(.75,3),(2,0),(3,1)],[(.5,1),(2.5,2)],
           [(0,0),(1.5,2),(2.25,1)],[(.5,2),(1,1),(2.5,0)]][bar%4]
    for b,deg in motif:
        note(at+beat*b,ch[deg]+12,1.68,.04 if sparse else .054,.24*np.sin(bar+b),'bell')
for j,n in enumerate([50,57,61,66,76]):note(88+j*.11,n,3.9,.079,.2*j-.4)
for gap in [7.5,17.5,37.5,46,57,65,72.5,82,88]:
    i=int(gap*SR); f=int(.56*SR)
    mix[i-f:i]*=np.linspace(1,.18,f)[:,None]
    mix[i:i+1700]*=np.linspace(.18,1,1700)[:,None]
for d,v in [(.202,.10),(.314,.127),(.472,.086),(.604,.064),(.94,.032)]:
    j=int(d*SR);mix[j:]+=v*mix[:-j,::-1]

# The keyboard, moving file and two-note confirmation are timed to the visuals.
def click(at,v=.1,p=.15):
    t=time(.094);f=rng.uniform(640,1160)
    put(at,v*(.56*noise(t,[1800,5600])+np.sin(tau*t*f)+.84*np.sin(tau*t*231))*np.exp(-71*t)*env(t,.001,.01),p)
def swish(at,d=.62,p=.28,v=.023):
    t=time(d);u=t/d
    y=noise(t,[490,2700])*np.sin(np.pi*u)**2
    put(at-d*.54,y*(1-u)*v,-p);put(at-d*.54,y*u*v,p)
    put(at-d*.54,v*1.4*np.sin(tau*(t*107+220*t*t))*np.sin(np.pi*u)**3)
def success(at,p=.13):
    note(at,81,.83,.085,p,'bell');note(at+.142,86,1.05,.083,p,'bell')
for at in (7.5,17.5,27.5,37.5,46,57,65,68.7,72.5,82,88):
    swish(at,.8,.65,.038)
for at in (19.33,24.98,34.96):click(at,.18,.26)
for at,d,n in [(21.85,1.66,7),(29.05,4.72,30),(38.23,1.79,21)]:
    for i in range(n):click(at+(i+.88)*d/n+rng.uniform(-.017,.017),rng.uniform(.062,.119),i/n*.48-.19)
for at in [25.7,61.72,69.68,90.44]:success(at)
for at in [8.6,11.54,15.4,38.98,40.73,42.35,46.46,49.16,52.12,55.51,65.08,66.66,68.22,75.2,84.66]:
    note(at,78,1.04,.089,.12,'bell')
for at in (10.2,13.9,47.8,53.8,66.1,67.68):swish(at,1.24,.83 if at<65 else -.83,.031)
mix*=np.minimum(1,np.minimum(time(length)/.23,(length-time(length))/2.44))[:,None]

from film import times,folder
import subprocess as sp, imageio_ffmpeg as ff
speech=np.zeros(SR*length)
from relay.voice import offsets
for i,beg in enumerate(times[:-1]):
    fn=folder/'relay'/f'xiaoxiao{i:02}.mp3'
    args=[ff.get_ffmpeg_exe(),'-v','error','-i',fn,'-af','highpass=f=74,equalizer=f=6200:t=q:w=1.1:g=-1.65,acompressor=threshold=0.135:ratio=1.75:attack=18:release=140',
          '-ar','48000','-ac','1','-f','f32le','-']
    x=np.frombuffer(sp.check_output(args),np.float32).astype(np.float64)
    rms=np.sqrt(np.mean(x[:len(x)//2400*2400].reshape(-1,2400)**2,axis=1))
    x*=.114/np.sqrt(np.mean(rms[rms>.009]**2))
    n=round((beg+offsets[i])*SR)
    end=n+np.nonzero(abs(x)>.01)[0][-1];assert end/SR<times[i+1]-.31
    speech[n:n+len(x)]+=x
    print(i,round(n/SR,2),'to',round(end/SR,2),flush=True)
# Smooth under the voice; let the music breathe at the start and tail of each shot.
from scipy.ndimage import maximum_filter1d,gaussian_filter1d
meter=np.sqrt(np.mean(speech.reshape(-1,480)**2,axis=1))
active=gaussian_filter1d(maximum_filter1d(np.clip(meter*24,0,1),62),17)
mix*=np.interp(np.arange(len(speech))/480,np.arange(len(meter)),.72-.365*active)[:,None]
mix=.925*np.tanh((mix+speech[:,None])*1.35)
print('Peak and RMS dB:',20*np.log10([abs(mix).max(),np.sqrt(np.mean(mix**2))]))
write(folder/'score.wav',SR,np.round(mix*32767).astype(np.int16))
