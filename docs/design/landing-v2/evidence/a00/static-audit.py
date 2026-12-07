from html.parser import HTMLParser
from pathlib import Path
import json, sys

class Doc(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack=[]
        self.entries=[]
        self.heading=[]
    def handle_starttag(self, tag, attrs):
        attrs=dict(attrs)
        ancestry=self.stack.copy()
        self.entries.append((tag,attrs,ancestry))
        if tag not in ("area","base","br","col","embed","hr","img","input","link","meta","param","source","track","wbr"):
            self.stack.append((tag,attrs))
    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag,attrs)
        if self.stack and self.stack[-1][0]==tag:
            self.stack.pop()
    def handle_endtag(self, tag):
        for i in range(len(self.stack)-1,-1,-1):
            if self.stack[i][0]==tag:
                self.stack=self.stack[:i]
                break
    def handle_data(self, data):
        if any(tag=="h1" for tag,_ in self.stack):
            self.heading.append(data)
def under(anc,tag=None,cls=None):
    return any((tag is None or t==tag) and (cls is None or cls in (a.get("class") or "").split()) for t,a in anc)

routes={}
for route in ["/","/landing/","/pricing/","/help/","/privacy/","/terms/","/login/"]:
    file=Path(sys.argv[1]) / route.strip("/") / "index.html"
    parser=Doc()
    parser.feed(file.read_text())
    e=parser.entries
    routes[route]={
        "html":[{k:a.get(k) for k in ("lang","dir")} for t,a,_ in e if t=="html"],
        "main_count":sum(t=="main" for t,_,_ in e),
        "h1_count":sum(t=="h1" for t,_,_ in e),
        "heading":"".join(parser.heading).strip(),
        "canonical":[a.get("href") for t,a,_ in e if t=="link" and a.get("rel")=="canonical"],
        "robots":[a.get("content") for t,a,_ in e if t=="meta" and a.get("name")=="robots"],
        "static_nojs_links":[a.get("href") for t,a,anc in e if t=="a" and under(anc,"noscript")],
        "hero_images":[{k:a.get(k) for k in ("src","width","height","loading","fetchpriority","alt")} for t,a,anc in e if t=="img" and under(anc,cls="mkt-hero")],
        "hero_demo_anchors":[a.get("href") for t,a,anc in e if t=="a" and a.get("href")=="#demo" and under(anc,cls="mkt-hero")],
        "skip_links":[a.get("href") for t,a,_ in e if t=="a" and a.get("href")=="#main"],
        "essential_external_assets":[a.get("src") or a.get("href") for t,a,_ in e if (t in {"img","script","source"} or (t=="link" and a.get("rel") in {"stylesheet","preload","modulepreload"})) and (a.get("src") or a.get("href") or "").startswith(("https:","http:","//"))],
    }
print(json.dumps(routes,ensure_ascii=False,indent=2))
