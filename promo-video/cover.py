"""Typeset the Magpie artwork for the three publishing formats. Run from the repo root."""
import skia as sk
from film import folder, font, logo

dest = folder / 'covers'
sampling = sk.SamplingOptions(sk.CubicResampler.Mitchell())
heading = '让 AI 操作服务器'
subheading = '私钥不用给 AI'


def gradient(y, bottom, colors):
    return sk.GradientShader.MakeLinear([(0, y), (0, bottom)], colors)


def backdrop(c, portrait, w, h):
    name = 'portrait' if portrait else 'wide'
    pic = sk.Image.open(str(dest / f'{name}-art.webp'))
    # Keep the eyes and the full key inside the crop. Extend only the studio edges.
    scale = 1.15 if h == 864 else 1
    dw = w * scale
    dh = dw * pic.height() / pic.width()
    dx, dy = (w - dw) * .60, (h - dh) * .50
    mat = sk.Matrix.MakeAll(dw / pic.width(), 0, dx, 0, dh / pic.height(), dy, 0, 0, 1)
    shader = pic.makeShader(samplingOptions=sampling, localMatrix=mat)
    c.drawPaint(sk.Paint(Shader=shader))
    if dy > .1:
        c.drawPaint(sk.Paint(Shader=gradient(0, dy + 28, [0xff020919, 0x00020919])))
        c.drawPaint(sk.Paint(Shader=gradient(h - dy - 40, h, [0x00020919, 0xff020919])))


def label(c, words, x, top, target_width, colors, weight=900):
    # Fit by actual glyph bounds instead of nominal line height, including mixed Latin/CJK.
    face = font(180, weight)
    assert all(face.textToGlyphs(words)), words
    ink = sk.Rect()
    face.measureText(words, bounds=ink)
    scale = target_width / ink.width()
    c.save()
    c.translate(x, top)
    c.scale(scale, scale)
    paint = sk.Paint(AntiAlias=True, Shader=gradient(0, ink.height(), colors))
    c.drawString(words, -ink.left(), -ink.top(), face, paint)
    c.restore()
    return top + ink.height() * scale


def draw(ratio, width, height):
    portrait = width < height
    w = 576 if portrait else 1152
    h = height * w / width
    surface = sk.Surface(width, height)
    c = surface.getCanvas()
    c.scale(width / w, width / w)
    backdrop(c, portrait, w, h)
    x, line_width, title_y = (42, 492, 98) if portrait else (63, 548, h / 2 - 74)
    badge = 38 if portrait else 53
    y = 33 if portrait else title_y - 111
    c.drawImageRect(logo, sk.Rect.MakeXYWH(x, y, badge, badge), sampling)
    white = [0xffffffff, 0xffe4f0ff]
    gold = [0xffffecb0, 0xffffd374, 0xffffb033]
    label(c, 'opsbox', x + badge * 1.26, y + badge * .13, badge * 2.70, white, 'num')
    end = label(c, heading, x, title_y, line_width, white)
    end = label(c, subheading, x, end + (20 if portrait else 33), line_width, gold)
    assert end < (272 if portrait else h * .76), end
    output = dest / f'opsbox-{ratio}.jpg'
    surface.makeImageSnapshot().save(str(output), sk.kJPEG, 95)
    print(output.name, width, height, output.stat().st_size, 'bytes')


if __name__ == '__main__':
    draw('16x9', 3840, 2160)
    draw('4x3', 1920, 1440)
    draw('3x4', 1536, 2048)
