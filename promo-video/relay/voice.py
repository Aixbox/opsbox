"""Chinese narration, with written and spoken forms kept separate."""
from pathlib import Path
import asyncio, edge_tts, av, json, re
root=Path(__file__).parent
voice='zh-CN-XiaoxiaoNeural'
offsets=[.59,.44,.46,.34,.53,.37,.65,.85,.41,.66,.61]
# Rates describe delivery, not playback speed. Keep the speaker's native pitch.
lines=[
 (-2, '想让 AI 用命令行操作服务器，', '就得把私钥交给大模型吗？'),
 (-3, '不用。助手调用本机的命令行工具，', '由 opsbox 通过 SSH 连接服务器。'),
 (-4, '你看，先在 opsbox 里加一台测试机。', '给这条 SSH 连接起个名字，就叫 staging。'),
 (0, '你可以这样问：', '使用 sshctl CLI 帮我看看，', '测试机 staging 还剩多少磁盘空间？'),
 (-4, '这条命令，交给助手来写。', '中间是连接名，后面是服务器要执行的命令。'),
 (-4, '命令行工具先把请求交给本机的 opsbox。', '它按名字找到这条 SSH 连接，再把命令发到测试机上。'),
 (-4, '测试机一查，结果出来了。', '这个分区，还剩 68G。'),
 (-3, '结果沿原路返回。', '回到刚才的对话里，答案就在这儿。'),
 (-5, '那私钥放哪儿呢？', '就加密存在你自己的电脑上。', '需要认证时，opsbox 在本机完成。'),
 (-5, '大模型能看到查询结果，', '看不到你的私钥。'),
 (-6, 'opsbox。让 AI 操作服务器，', '把私钥留在自己的电脑上。'),
]
# 航 is a single-reading homophone of 行 (háng). Only change the speech input.
def spoken(s):
    return s.replace('命令行','命令航').replace('opsbox','Ops Box').replace('SSH','S S H').replace('sshctl CLI','S S H C T L，C L I').replace('68G','六十八个 G')
async def record(i,line):
    speed,*parts=line
    fn=root/f'xiaoxiao{i:02}.mp3'
    text=spoken(''.join(parts))
    if fn.exists() and fn.with_suffix('.jsonl').exists():
        data=[json.loads(s) for s in fn.with_suffix('.jsonl').read_text(encoding='utf-8').splitlines()]
        if re.sub(r'\W','',''.join(w['text'] for w in data))!=re.sub(r'\W','',text):
            raise ValueError(f'Back up and remove the old audio and alignment before replacing {fn.name}')
    if not fn.exists():
        for attempt in range(3):
            try:
                audio=edge_tts.Communicate(text,voice,rate=f'{speed:+}%',boundary='WordBoundary')
                tmp=fn.with_suffix('.part');await audio.save(str(tmp),str(fn.with_suffix('.jsonl')));tmp.replace(fn);break
            except Exception as e:
                print(i,type(e).__name__,flush=True)
                if attempt==2:raise
    with av.open(str(fn)) as f:print(i,round(f.duration/1e6,3),flush=True)
def subtitles(times):
    def clock(t):
        m,s=divmod(round(1000*t),60000)
        return f'00:{m:02}:{s//1000:02},{s%1000:03}'
    cues=[];printed=[];hints=[]
    for i,(_, *parts) in enumerate(lines):
        data=[json.loads(s) for s in (root/f'xiaoxiao{i:02}.jsonl').read_text(encoding='utf-8').splitlines()]
        raw=''.join(w['text'] for w in data)
        assert raw.count('命令航')==''.join(parts).count('命令行')
        normalize=lambda s:re.sub(r'\W','',s)
        assert normalize(raw)==normalize(spoken(''.join(parts)))
        base=times[i]+offsets[i]
        j=0
        for k,part in enumerate(parts):
            start=round(base+data[j]['offset']/1e7,2)
            upto=len(normalize(spoken(part)))
            while upto>0:
                upto-=len(normalize(data[j]['text']));j+=1
            assert upto==0
            end=round(base+data[j]['offset']/1e7-.02,2) if j<len(data) else round(min(times[i+1]-.26,base+(data[-1]['offset']+data[-1]['duration'])/1e7+.65),2)
            assert end>start and (not cues or cues[-1][1]<start)
            cues.append([start,end,part]);printed.append(f'{len(cues)}\n{clock(start)} --> {clock(end)}\n{part}\n')
        hints.extend(round(base+w['offset']/1e7,2) for w in data if '航' in w['text'])
    (root/'zh.srt').write_text('\n'.join(printed),encoding='utf-8')
    page=Path('docs/promo-video-plan.html');s=page.read_text(encoding='utf-8')
    a=s.index('    const narration = [\n')+len('    const narration = [\n');b=s.index('    ];',a)
    page.write_text(s[:a]+''.join('      '+json.dumps(v,ensure_ascii=False)+',\n' for v in cues)+s[b:],encoding='utf-8')
    print(len(cues),'captions; háng at',hints)

async def main():
    for n in range(0,len(lines),3):await asyncio.gather(*(record(i,lines[i]) for i in range(n,min(n+3,len(lines)))))
if __name__=='__main__':
    import sys
    sys.path.insert(0,str(root.parent))
    from film import times
    asyncio.run(main());subtitles(times)
