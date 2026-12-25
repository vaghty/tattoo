"""Generate static evidence chart only from measured records in MAXIMUM-CAPACITY.json."""
import json
from pathlib import Path
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
p=Path(__file__).parent;j=json.loads((p/'MAXIMUM-CAPACITY.json').read_text());a=j['static_L0'];b=j['static_L1_partial']
fig,axs=plt.subplots(1,3,figsize=(14,4.4))
labels=['L0 complete\n180s (smoke)','L1 incomplete\n261.6s observed']
colors=['#0f766e','#b45309']
vals=[a['actual_valid_rps'],b['partial_response_cadence_approx_rps']]
bars=axs[0].bar(labels,vals,color=colors)
bars[1].set_hatch('//')
axs[0].set_ylabel('Responses/s');axs[0].set_title('Observed cadence (not max capacity)')
for rect,v in zip(bars,vals):axs[0].text(rect.get_x()+rect.get_width()/2,v+.12,f'{v:.2f}',ha='center',fontsize=10)
axs[0].set_ylim(0,6)
for i,(k,name) in enumerate([('p95_ms','p95'),('p99_ms','p99')]):
 xs=[j-.16+i*.32 for j in range(2)]
 bs=axs[1].bar(xs,[a[k],b[k]],width=.31,color=['#0f766e','#b45309'],alpha=1 if i==0 else .60,label=name)
 bs[1].set_hatch('//')
axs[1].set_xticks([0,1],labels);axs[1].set_ylabel('Milliseconds');axs[1].set_title('Observed response latency');axs[1].legend()
cpu=[a['resource']['peak_host_cpu_percent'],b['peak_host_cpu_percent']]
bars=axs[2].bar(labels,cpu,color=colors);bars[1].set_hatch('//')
axs[2].set_ylim(0,18);axs[2].set_ylabel('Sampled host CPU (%)');axs[2].set_title('Sampled CPU peak')
for rect,v in zip(bars,cpu):axs[2].text(rect.get_x()+rect.get_width()/2,v+.4,f'{v:.1f}%',ha='center')
fig.suptitle('Vaghty • isolated static router only • full-app capacity not established',fontsize=14,fontweight='bold')
fig.text(.5,.015,'Hatching = interrupted L1; no completed baseline, no sustainable/upper-bound claim.  Other axes unmeasured.',ha='center',fontsize=10)
fig.tight_layout(rect=(0,.06,1,.91));fig.savefig(p/'capacity-chart.svg',bbox_inches='tight');plt.close(fig)
