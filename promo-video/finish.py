"""Master audio, embed chapter titles, fast-start mux, then check the whole file."""
import subprocess as sp
from pathlib import Path
import re, imageio_ffmpeg as ff, av
from film import times, chapters, folder, FPS

page=Path('docs/promo-video-plan.html').read_text(encoding='utf-8')
items=re.findall(r'data-at="([.0-9]+)"><time>([.0-9:]+)</time>([^<]+)',page)
assert len(items)==len(chapters)
metadata=[';FFMETADATA1','title=让 AI Agent 用 CLI 操作服务器，私钥留在本机。','artist=opsbox','comment=本机 opsbox 通过 SSH 中转，使用模拟数据。中文合成旁白。']
for i,(at,clock,title) in enumerate(items):
    m,s=clock.split(':')
    assert int(m)*60+float(s)==float(at)==times[i] and chapters[i]==title
    metadata+=['[CHAPTER]','TIMEBASE=1/1000',f'START={int(times[i]*1000)}',f'END={int(times[i+1]*1000)}',f'title={title}']
(folder/'chapters.txt').write_text('\n'.join(metadata)+'\n',encoding='utf-8')
print('Web & film: 11 chapters aligned',flush=True)
if __name__=='__main__':
    target=folder/'master.mp4'
    cmd=[ff.get_ffmpeg_exe(),'-v','error','-xerror']
    sp.run(cmd+['-y','-i',folder/'picture.mp4','-i',folder/'score.wav','-f','ffmetadata','-i',folder/'chapters.txt','-i',folder/'relay'/'zh.srt',
           '-map','0:v:0','-map','1:a:0','-map','3:s:0','-map_metadata','2','-map_chapters','2','-c:v','copy',
           '-c:s','mov_text','-disposition:s:0','0','-metadata:s:s:0','language=zho','-metadata:s:s:0','handler_name=简体中文',
           '-metadata:s:a:0','language=zho','-c:a','aac','-b:a','256k','-ar','48000','-ac','2','-movflags','+faststart',target],check=True)
    with av.open(str(target)) as src:
        v=src.streams.video[0];a=src.streams.audio[0]
        print(v.cctx.name,v.cctx.width,v.cctx.height,v.average_rate,v.frames,v.duration*v.time_base,a.cctx.name,a.cctx.sample_rate,a.duration*a.time_base,target.stat().st_size,flush=True)
        assert (v.cctx.width,v.cctx.height,v.average_rate,v.frames)==(3840,2160,FPS,5760)
        assert a.duration*a.time_base==v.duration*v.time_base==96 and v.start_time==a.start_time==0
        assert src.streams.subtitles[0].frames>=23
        assert target.stat().st_size<100*1024*1024
        print('Chapter markers:',[c['metadata']['title'] for c in src.chapters()],flush=True)
        assert [c['metadata']['title'] for c in src.chapters()]==chapters
    sp.run(cmd+['-i',target,'-map','0:v:0','-map','0:a:0','-f','null','-'],check=True)
    print('Full decode OK')
