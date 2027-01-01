#!/usr/bin/env python3
# Instrukcje PDF: docs/INSTRUKCJA-PL.md / -EN.md -> HTML -> PDF (Chromium z Playwright, przez node).
# Uruchom z katalogu docs/:  python3 pdf.py   (wymaga: pip install markdown; node z modułem playwright)
# Wynik: sTRXdr-instrukcja-PL.pdf i sTRXdr-manual-EN.pdf (nazwy BEZ numeru wersji – linki na stronie się nie zmieniają).
# Zrzuty ekranu: docs/zrzuty/. Wygląd jak w PDF-ach do 3.0.4 (skrypt Groka pdf.py z kopii zapasowej).
# 3.2.0 (prośba Tomka): spis treści klikalny – rozdziały i podrozdziały są odnośnikami do stron z tematem,
# a PDF ma zakładki (outline) w panelu czytnika.
# 3.7.0 (prośba Tomka): odesłania w tekście też są odnośnikami – numery rozdziałów („28.2”, „rozdział 5”)
# i miejsca w Ustawieniach („⚙ Ustawienia → CAT”), patrz link_refs.
import base64, html as H, os, re, subprocess, sys
import markdown

os.chdir(os.path.dirname(os.path.abspath(__file__)))
# numer z nagłówka instrukcji (w src/main.go bywa już numer wersji testowej)
VER = re.search(r"^# sTRXdr ([0-9.]+)", open("INSTRUKCJA-PL.md", encoding="utf-8").read()).group(1)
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
a.ref{color:#a85600;text-decoration:underline}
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

# Karta Ustawień (PL / EN) -> rozdział, który ją opisuje.
CARDS = {
    "Radio": "4.3", "CAT": "6.2", "Audio": "7", "Nadawanie": "16.2", "Transmit": "16.2",
    "PTT i skróty": "22", "PTT &amp; shortcuts": "22", "Klaster": "13.1", "Cluster": "13.1",
    "Telefon / Internet": "19.2", "Phone / Internet": "19.2", "Wygląd": "12.5", "Appearance": "12.5",
    "Stacja i QRZ": "14", "Station &amp; QRZ": "14", "Kopie radia": "21", "Radio backups": "21",
    "CW / FT8 / PSK31 / SSTV conf": "17.1.4", "Diagnostyka": "24.3", "Diagnostics": "24.3",
    "Kontakt": "24.2", "Contact": "24.2", "Wersja": "3.2", "Version": "3.2",
    "Problemy i rozwiązania": "28", "Troubleshooting": "28",
}
WORD = r"(?:[Rr]ozdz(?:iał\w*|\.)|[Pp]odrozdział\w*|[Cc]hapters?|[Ss]ections?)"
NUM = r"\d{1,2}(?:\.\d{1,2}){0,2}"


def link_refs(body):
    """Numery rozdziałów i karty Ustawień w tekście -> odnośniki. „(3.2)” to zwykle numer wersji, więc numery
    3.x są odnośnikami tylko po słowie „rozdział”; sama liczba w nawiasie – od 7 (mniejsze to wyliczenia)."""
    ids = {}
    for hid, txt in re.findall(r'<h[234] id="([^"]+)">(.*?)</h[234]>', body):
        m = re.match(r"(\d+(?:\.\d+)*)\.? ", re.sub(r"<[^>]+>", "", txt))
        if m:
            ids[m.group(1)] = hid
    a = lambda n, txt: f'<a class="ref" href="#{ids[n]}">{txt}</a>' if n in ids else txt
    nums = lambda s: re.sub(NUM, lambda m: a(m.group(0), m.group(0)), s)
    many = NUM + r"(?:(?:, | i | and |–)" + NUM + r")*"

    def text(s):
        s = re.sub(WORD + r" " + many + r"(?![\d,]*\d)", lambda m: nums(m.group(0)), s)
        s = re.sub(r"\((\d{1,2}(?:\.\d{1,2}){0,2}(?!–\d+\))(?:(?:, | i | and |–)" + NUM + r")*)(?=[):;])",
                   lambda m: "(" + re.sub(NUM, lambda n: a(n.group(0), n.group(0)) if float(".".join(n.group(0).split(".")[:2])) >= 4
                                          and ("." in n.group(0) or int(n.group(0)) >= 7) else n.group(0), m.group(1)), s)
        # reszta: „12.4 i 13.8”, „– 28.2” (bez liczb z jednostką, wersji i godzin)
        return re.sub(r"(?<![\d.,#>\-−+×/])(?<!Hamlib )(?<!CDM )(" + NUM + r")(?![\d<]|[.,]\d| ?(?:[kMG]?Hz|MB|GB|W\b|V\b|s\b|dB|ms|×))",
                      lambda m: a(m.group(1), m.group(1)) if "." in m.group(1) and int(m.group(1).split(".")[0]) >= 4 else m.group(0), s)

    out, skip = [], 0
    for part in re.split(r"(<[^>]+>)", body):
        if re.match(r"<(h[1-6]|code|pre|a|th)\b", part):
            skip += 1
        elif re.match(r"</(h[1-6]|code|pre|a|th)>", part):
            skip -= 1
        elif not part.startswith("<") and not skip:
            part = text(part)
        out.append(part)
    body = "".join(out)
    names = "|".join(sorted(map(re.escape, CARDS), key=len, reverse=True))
    return re.sub(r"(⚙(?:</strong>)? ?(?:<strong>)?(?:Ustawienia|Settings)?(?:</strong>)? → (?:<strong>)?)(" + names + r")(?![\w])",
                  lambda m: m.group(1) + a(CARDS[m.group(2)], m.group(2)), body)


NODE = r"""
const {chromium}=require('playwright');
(async()=>{const b=await chromium.launch();const p=await b.newPage();
await p.goto('file://'+process.argv[1],{waitUntil:'networkidle'});
await p.pdf({path:process.argv[2],format:'A4',printBackground:true,displayHeaderFooter:true,outline:true,tagged:true,
 headerTemplate:'<span></span>',footerTemplate:'<div style="font-size:7.5pt;color:#999;width:100%;text-align:center">powered by SQ9TN · www.qrz.com/db/SQ9TN · <span class="pageNumber"></span>/<span class="totalPages"></span></div>',
 margin:{top:'16mm',bottom:'18mm',left:'14mm',right:'14mm'}});await b.close()})();
"""
for L, out in (("PL", "sTRXdr-instrukcja-PL.pdf"), ("EN", "sTRXdr-manual-EN.pdf")):
    md = open(f"INSTRUKCJA-{L}.md", encoding="utf-8").read()
    md = re.sub(r"(?m)^(?![-*] |\d+\. |\s|\||<|#|>)(.+)\n(?=- |1\. )", r"\1\n\n", md)  # lista zaraz po akapicie (GitHub ją widzi, markdown nie)
    # podpunkty z wcięciem 2–3 spacji (GitHub je rozumie) – biblioteka markdown wymaga 4, inaczej zlewa je z listą nadrzędną
    md = re.sub(r"(?m)^ {2,3}(?=(?:[-*]|\d+\.) )", "    ", md)
    body = markdown.markdown(md, extensions=["tables", "md_in_html", "attr_list", "toc"])
    title_toc = "Spis treści" if L == "PL" else "Contents"
    body = re.sub(r'(<div class="toc">).*?(</div>)', lambda m: m.group(1) + f"<p><strong>{title_toc}</strong></p>" + toc_links(body) + m.group(2), body, count=1, flags=re.S)
    head, main = body.split("<h2", 1)
    body = link_refs(head + "<h2" + main)
    title = f"sTRXdr {VER} – " + ("instrukcja" if L == "PL" else "manual")
    html = f'<!doctype html><html lang="{L.lower()}"><head><meta charset="utf-8"><title>{title}</title><style>{CSS}</style></head>' \
           f'<body><div class="cover"><img src="data:image/png;base64,{ICO}"></div>{body}</body></html>'
    h = os.path.abspath(f"_pdf-{L}.html")
    open(h, "w", encoding="utf-8").write(html)
    subprocess.run(["node", "-e", NODE, h, os.path.abspath(out)], check=True)
    os.remove(h)
    print(out, os.path.getsize(out))
sys.exit(0)
