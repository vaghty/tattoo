import { ArrowLeft, NotebookPen } from 'lucide-react';
import { demoAppointments, services } from '@/lib/demo';

const lastVisit = demoAppointments.find(item => item.completed);
const lastServices = services.filter(service => lastVisit?.serviceIds.includes(service.id));

export function CustomerRelationships() {
  return <section className="mkt-shell mkt-crm" data-landing-section="crm" aria-labelledby="crm-title">
    <div>
      <h2 id="crm-title">مراجعهٔ قبلی را به یاد داشته باش.</h2>
      <p className="mkt-lead">سابقهٔ مراجعه و یادداشت خصوصی هر مشتری را در دفترت ببین تا برای نوبت بعدی آماده باشی.</p>
      <a className="mkt-text-link" href="/help/#share">معرفی صفحه به مشتری‌ها<ArrowLeft size={18} aria-hidden="true"/></a>
    </div>
    <div className="mkt-crm-card">
      <p className="mkt-crm-label"><NotebookPen size={19} aria-hidden="true"/>پروندهٔ نمونه</p>
      {lastVisit ? <strong>{lastVisit.client}</strong> : null}
      <dl>
        {lastServices.length ? <div><dt>آخرین مراجعه</dt><dd>{lastServices.map(service => service.name).join(' و ')}</dd></div> : null}
        <div><dt>یادداشت خصوصی</dt><dd>برای مراجعهٔ بعدی، مدل کوتاهی قبلی را مرور کن.</dd></div>
      </dl>
    </div>
  </section>;
}
