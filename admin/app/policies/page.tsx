"use client";
import { useRemote } from "@/hooks/use-remote";
import { useSession } from "@/components/providers";
import { ErrorState, Loading } from "@/components/states";
import { ApiError } from "@/lib/api";
import { money } from "@/lib/format";
export default function Page() {
  const p = useSession();
  return p.permissions.includes("policies.read") ? (
    <Policies />
  ) : (
    <ErrorState error={new ApiError("مجوز مشاهدهٔ سیاست‌ها را ندارید.", 403)} />
  );
}
function Policies() {
  const { data, error, loading, refresh } =
    useRemote<Record<string, string>>("/policies");
  return (
    <>
      <div className="page-heading">
        <div>
          <div className="breadcrumb">راهبری / سیاست‌ها</div>
          <h1>سیاست‌های جاری</h1>
          <p>
            مرجع خواندنی رفتار فعلی پلتفرم؛ تغییر سیاست از این صفحه فعال نیست.
          </p>
        </div>
      </div>
      {loading ? (
        <Loading />
      ) : error ? (
        <ErrorState error={error} retry={refresh} />
      ) : data ? (
        <>
          <section className="detail-panel">
            <h2>
              سیاست فعال: <bdi>{data.policy_version}</bdi>
            </h2>
            <dl className="details">
              <div>
                <dt>کمیسیون</dt>
                <dd>{money(data.commission_rial)}</dd>
              </div>
              <div>
                <dt>هزینهٔ رزرو</dt>
                <dd>{money(data.booking_fee_rial)}</dd>
              </div>
              <div>
                <dt>جریمهٔ مشتری</dt>
                <dd>{money(data.customer_penalty_rial)}</dd>
              </div>
              <div>
                <dt>بیعانهٔ خدمت</dt>
                <dd>انتخاب کسب‌وکار، از صفر تا صد درصد</dd>
              </div>
              <div>
                <dt>مرجع</dt>
                <dd>
                  <bdi>{data.source}</bdi>
                </dd>
              </div>
            </dl>
          </section>
          <section className="detail-panel mt-6">
            <h2>نیازمند تصمیم و تأیید</h2>
            <p className="muted">
              استاندارد تأیید کسب‌وکار و نشان اعتماد، حدود اختیار مالی، فرایند
              اعتراض و محدودیت حساب، نگهداری داده، پلن‌های پولی و آستانه‌های
              تبلیغات هنوز مجوز عملیاتی ندارند. ابزار هوش مصنوعی فعال نیست.
            </p>
            <p className="muted mt-3">
              نسخهٔ ثبت‌شده در هر نوبت، مرجع همان نوبت است. پیشنهادهای قدیمی
              کارمزد به قرارداد فعلی اعمال نمی‌شوند.
            </p>
          </section>
        </>
      ) : null}
    </>
  );
}
