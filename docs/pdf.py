#!/usr/bin/env python3
# Instrukcje PDF: docs/INSTRUKCJA-PL.md / -EN.md -> HTML -> PDF (Chromium z Playwright, przez node).
# Uruchom z katalogu docs/:  python3 pdf.py   (wymaga: pip install markdown; node z modułem playwright)
# Wynik: sTRXdr-instrukcja-PL.pdf i sTRXdr-manual-EN.pdf (nazwy BEZ numeru wersji – linki na stronie się nie zmieniają).
# Zrzuty ekranu: docs/zrzuty/. Wygląd jak w PDF-ach do 3.0.4 (skrypt Groka pdf.py z kopii zapasowej).
# 3.2.0 (prośba Tomka): spis treści klikalny – rozdziały i podrozdziały są odnośnikami do stron z tematem,
# a PDF ma zakładki (outline) w panelu czytnika.
import base64, html as H, os, re, subprocess, sys
import markdown

os.chdir(os.path.dirname(os.path.abspath(__file__)))
VER = re.search(r'const Version = "([0-9.]+)"', open("../src/main.go", encoding="utf-8").read()).group(1)
ICO = base64.b64encode(open("../src/winres/icon-256.png", "rb").read()).decode()
CSS = """
@page{size:A4;margin:16mm 14mm 18mm 14mm}
body{font-family:'DejaVu Sans',Arial,sans-serif;font-size:10.2pt;line-height:1.45;color:#1b1b1b}
h1{font-size:22pt;color:#c46a00;margin:0 0 4pt;border-bottom:3px solid #ffb23f;padding-bottom:6pt}
h2{font-size:15pt;color:#c46a00;margin-top:18pt;page-break-before:always;border-bottom:1px solid #e5c48f;padding-bottom:3pt}
h3{font-size:11.5pt;color:#7a3e00;margin:12pt 0 4pt;page-break-after:avoid}
img{max-width:100%;border:1px solid #bbb;border-radius:4px;margin:6pt 0;page-break-inside:avoid}
p:has(> img){text-align:center;page-break-inside:avoid}
table{border-collapse:collapse;width:100%;margin:6pt 0;font-size:9.2pt;page-break-inside:auto}
th,td{border:1px solid #ccc;padding:3pt 5pt;vertical-align:top;text-align:left}
th{background:#fff1da}
tr{page-break-inside:avoid}
code{background:#f3efe8;padding:0 3px;border-radius:3px;font-size:9pt}
pre{background:#f3efe8;padding:6pt;border-radius:4px}
hr{border:0;border-top:1px solid #eee;margin:8pt 0}
.cover{display:flex;align-items:center;gap:14pt;margin-bottom:6pt}
.cover img{width:64pt;border:0;margin:0}
img[alt*="Telefon"],img[alt*="Phone"]{max-width:46%}
img[alt^="Panel"],img[alt$="panel"]{max-width:60%}
img[alt*="poziom"],img[alt*="landscape"]{max-width:80%}
.toc ol{padding-left:0;list-style:none;margin:4pt 0}
.toc li{margin:3pt 0;page-break-inside:avoid}
.toc a{color:#7a3e00;text-decoration:none}
.toc .ch>a{font-weight:700;font-size:10.5pt;color:#c46a00}
.toc .sub{font-size:8.6pt;line-height:1.5;margin:1pt 0 0 14pt;color:#666}
.toc .sub a{color:#555}
"""


def toc_links(body):
    """Spis treści z nagłówków h2/h3 (id z rozszerzenia toc) – każda pozycja jest odnośnikiem."""
    heads = re.findall(r'<h([23]) id="([^"]+)">(.*?)</h\1>', body)
    items, cur = [], None
    for lvl, hid, txt in heads:
        t = re.sub(r"<[^>]+>", "", txt)
        if lvl == "2" and re.match(r"\d+\. ", t):
            cur = [hid, t, []]
            items.append(cur)
        elif lvl == "3" and cur is not None:
            cur[2].append((hid, t))
    out = []
    for hid, t, subs in items:
        sub = " · ".join(f'<a href="#{h}">{x}</a>' for h, x in subs)
        out.append(f'<li class="ch"><a href="#{hid}">{t}</a>' + (f'<div class="sub">{sub}</div>' if sub else "") + "</li>")
    return "<ol>" + "".join(out) + "</ol>"

NODE = r"""
const {chromium}=require('playwright');
(async()=>{const b=await chromium.launch();const p=await b.newPage();
await p.goto('file://'+process.argv[1],{waitUntil:'networkidle'});
await p.pdf({path:process.argv[2],format:'A4',printBackground:true,displayHeaderFooter:true,outline:true,tagged:true,
 headerTemplate:'<span></span>',footerTemplate:'<div style="font-size:7.5pt;color:#999;width:100%;text-align:center">powered by SQ9TN · www.qrz.com/db/SQ9TN · <span class="pageNumber"></span>/<span class="totalPages"></span></div>',
 margin:{top:'16mm',bottom:'18mm',left:'14mm',right:'14mm'}});await b.close()})();
"""
for L, out in (("PL", "sTRXdr-instrukcja-PL.pdf"), ("EN", "sTRXdr-manual-EN.pdf")):
    body = markdown.markdown(open(f"INSTRUKCJA-{L}.md", encoding="utf-8").read(), extensions=["tables", "md_in_html", "attr_list", "toc"])
    title_toc = "Spis treści" if L == "PL" else "Contents"
    body = re.sub(r'(<div class="toc">).*?(</div>)', lambda m: m.group(1) + f"<p><strong>{title_toc}</strong></p>" + toc_links(body) + m.group(2), body, count=1, flags=re.S)
    title = f"sTRXdr {VER} – " + ("instrukcja" if L == "PL" else "manual")
    html = f'<!doctype html><html lang="{L.lower()}"><head><meta charset="utf-8"><title>{title}</title><style>{CSS}</style></head>' \
           f'<body><div class="cover"><img src="data:image/png;base64,{ICO}"></div>{body}</body></html>'
    h = os.path.abspath(f"_pdf-{L}.html")
    open(h, "w", encoding="utf-8").write(html)
    subprocess.run(["node", "-e", NODE, h, os.path.abspath(out)], check=True)
    os.remove(h)
    print(out, os.path.getsize(out))
sys.exit(0)
