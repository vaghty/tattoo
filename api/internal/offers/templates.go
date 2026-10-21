package offers

// Templates are editable presets of the same validated rules and reward policy.
// Event dates are deliberately supplied by the business, never inferred annually.
type Template struct {
	ID          string     `json:"id"`
	Icon        string     `json:"icon"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Enabled     bool       `json:"enabled"`
	NeedsDates  bool       `json:"needs_dates"`
	Definition  Definition `json:"definition"`
}

func Templates() []Template {
	out := []Template{}
	add := func(id, icon, title, description, category string, percent int, rules []Rule, reward Reward, private bool) {
		d := Definition{Name: title, Description: description, Message: description, Category: category, TemplateID: id, Discount: Discount{Type: "percentage", Value: money(int64(percent))}, Audience: "everyone", Rules: rules, Reward: reward, Visibility: Visibility{Public: !private, Profile: !private, Badge: !private, Services: true, Booking: true, Customer: true, Style: "gift"}, Notify: private}
		if private {
			d.Audience = "rules"
			d.UsagePeriod = "assignment"
			d.Visibility.Profile = true
		}
		if category == "scheduling" {
			d.Visibility.Style = "clock"
		}
		d.Defaults()
		if reward.Repeat {
			d.PerCustomerLimit = 10000
		}
		out = append(out, Template{id, icon, title, description, true, false, d})
	}
	add("personal", "gift", "تخفیف اختصاصی", "یک هدیه برای مشتری‌های منتخب؛ فقط برای خودشان دیده می‌شود.", "personal", 30, nil, Reward{}, true)
	out[0].Definition.Audience = "assigned"
	out[0].Definition.UsagePeriod = "lifetime"
	add("first_visit", "sparkles", "اولین نوبت با تخفیف", "اولین مراجعه به مجموعه، با یک پیشنهاد خوش‌آمدگویی.", "acquisition", 50, []Rule{{Type: "FIRST_COMPLETED_VISIT"}}, Reward{}, false)
	add("welcome", "hand", "خوش‌آمدگویی به مشتری جدید", "تا هفت روز پس از آشنایی با مجموعه فرصت رزرو داری.", "acquisition", 20, []Rule{{Type: "ASSOCIATED_WITHIN_DAYS", Count: 7}}, Reward{}, true)
	out[len(out)-1].Definition.Schedule.RelativeDays = 7
	add("grand_opening", "store", "افتتاحیه ویژه", "شروع همراهی‌مان را با تخفیف جشن می‌گیریم.", "acquisition", 30, nil, Reward{}, false)
	add("new_service", "scissors", "خدمت جدید، پیشنهاد ویژه", "خدمت تازه‌مان را با قیمت ویژه امتحان کن.", "acquisition", 25, nil, Reward{}, false)
	add("first_online", "smartphone", "اولین رزرو آنلاین", "اولین رزرو آنلاین تو در این مجموعه، با تخفیف.", "acquisition", 20, []Rule{{Type: "FIRST_ONLINE_BOOKING"}}, Reward{}, false)
	add("every_nth", "repeat", "هر چند نوبت، یک تخفیف", "هر سومین مراجعه با ۱۵٪ تخفیف.", "loyalty", 15, []Rule{{Type: "COMPLETED_VISIT_COUNT", Count: 3, Mode: "nth"}}, Reward{}, false)
	out[len(out)-1].Definition.PerCustomerLimit = 10000
	add("monthly", "calendar", "چالش وفاداری ماهانه", "سه مراجعهٔ انجام‌شده در یک ماه شمسی؛ هدیه برای نوبت بعدی.", "loyalty", 25, nil, Reward{Kind: "monthly", Count: 3, ValidDays: 30, Repeat: true}, true)
	add("frequent", "award", "جایزه مشتری وفادار", "بعد از ده مراجعه، هدیهٔ نوبت بعدی‌ات را دریافت کن.", "loyalty", 40, nil, Reward{Kind: "visits", Count: 10, ValidDays: 30}, true)
	add("vip", "crown", "پیشنهاد مشتریان ویژه", "همراهان با حداقل ده مراجعه به پیشنهاد ویژه دسترسی دارند.", "loyalty", 20, []Rule{{Type: "COMPLETED_VISIT_COUNT", Count: 10}}, Reward{}, true)
	out[len(out)-1].Definition.PerCustomerLimit = 10000
	add("milestone", "flag", "جایزه همراهی", "در هر پنجمین مراجعهٔ انجام‌شده، یک هدیه بگیر.", "loyalty", 25, nil, Reward{Kind: "visits", Count: 5, ValidDays: 30, Repeat: true}, true)
	add("spending", "wallet", "پاداش خرید", "با رسیدن دریافتی واقعی خدمات به سقف تعیین‌شده، هدیه بگیر.", "loyalty", 20, nil, Reward{Kind: "spend", Amount: "100000000", ValidDays: 30}, true)
	add("service_loyalty", "scissors", "وفاداری به یک خدمت", "پس از چهار مراجعهٔ خدمت منتخب، برای نوبت بعد هدیه بگیر.", "loyalty", 25, nil, Reward{Kind: "visits", Count: 4, ValidDays: 30, Repeat: true}, true)
	add("birthday", "cake", "هدیه تولد", "در ماه تولدت، یک پیشنهاد مخصوص خودت داری.", "loyalty", 30, []Rule{{Type: "BIRTHDAY_WINDOW", Mode: "month"}}, Reward{}, true)
	add("anniversary", "heart", "سالگرد همراهی", "ماه سالگرد اولین مراجعه‌ات را جشن می‌گیریم.", "loyalty", 20, []Rule{{Type: "ANNIVERSARY_WINDOW", Mode: "month"}}, Reward{}, true)
	add("inactive", "heart", "دلمون برات تنگ شده!", "اگر ۶۰ روز از آخرین مراجعه‌ات گذشته، منتظرت هستیم.", "reactivation", 25, []Rule{{Type: "DAYS_SINCE_LAST_VISIT", Count: 60}}, Reward{}, true)
	add("comeback", "calendar", "برگرد و تخفیف بگیر", "تا پایان این ماه شمسی برگرد و از پیشنهادت استفاده کن.", "reactivation", 25, []Rule{{Type: "DAYS_SINCE_LAST_VISIT", Count: 60}}, Reward{}, true)
	add("inactive_vip", "crown", "بازگشت مشتری ویژه", "هدیه‌ای برای همراهان وفاداری که مدتی از آن‌ها بی‌خبریم.", "reactivation", 30, []Rule{{Type: "COMPLETED_VISIT_COUNT", Count: 10}, {Type: "DAYS_SINCE_LAST_VISIT", Count: 60}}, Reward{}, true)
	add("follow_up", "repeat", "تخفیف نوبت بعدی", "پس از مراجعهٔ انجام‌شده، تا هفت روز برای رزرو بعدی فرصت داری.", "reactivation", 15, nil, Reward{Kind: "follow_up", ValidDays: 7, Repeat: true}, true)
	add("recovery", "hand", "فرصت دوباره", "پیشنهادی که مجموعه برای مراجعهٔ بعدی تو انتخاب کرده است.", "personal", 20, nil, Reward{}, true)
	out[len(out)-1].Definition.Audience = "assigned"
	out[len(out)-1].Definition.UsagePeriod = "lifetime"
	add("quiet_hours", "clock", "تخفیف ساعت‌های خلوت", "دوشنبه تا چهارشنبه، ساعت ۱۰ تا ۱۳ با قیمت ویژه.", "scheduling", 20, nil, Reward{}, false)
	out[len(out)-1].Definition.Schedule.Weekdays = []int{1, 2, 3}
	out[len(out)-1].Definition.Schedule.Hours = []TimeWindow{{"10:00", "13:00"}}
	add("last_minute", "timer", "لحظه آخری", "برای وقت‌های آزاد تا ۲۴ ساعت آینده، تخفیف بگیر.", "scheduling", 15, []Rule{{Type: "LAST_MINUTE_HOURS", Count: 24}}, Reward{}, false)
	add("empty_slot", "calendar", "پر کردن وقت‌های خالی", "یک وقت آزاد مشخص با قیمت ویژه؛ تا وقتی ظرفیت دارد.", "scheduling", 20, nil, Reward{}, false)
	add("tomorrow", "sun", "پیشنهاد فردا", "وقت آزاد فردا را با تخفیف رزرو کن.", "scheduling", 15, []Rule{{Type: "APPOINTMENT_TOMORROW"}}, Reward{}, false)
	add("weekday", "calendar", "تخفیف روزهای خاص", "روزهای منتخب مجموعه را با تخفیف رزرو کن.", "scheduling", 15, nil, Reward{}, false)
	out[len(out)-1].Definition.Schedule.Weekdays = []int{1, 2}
	add("low_demand", "chart", "روز خلوت، قیمت ویژه", "روزهایی که کمتر از ۳۰٪ ظرفیتشان پر شده، قیمت ویژه دارند.", "scheduling", 15, []Rule{{Type: "MAX_CAPACITY_PERCENT", Count: 30}}, Reward{}, false)
	add("early_bird", "sun", "رزرو صبح زود", "از ساعت ۹ تا ۱۱ با تخفیف مهمان ما باش.", "scheduling", 15, nil, Reward{}, false)
	out[len(out)-1].Definition.Schedule.Hours = []TimeWindow{{"09:00", "11:00"}}
	add("advance", "calendar", "زودتر رزرو کن", "با رزرو حداقل هفت روز زودتر، تخفیف بگیر.", "scheduling", 15, []Rule{{Type: "ADVANCE_BOOKING_DAYS", Count: 7}}, Reward{}, false)
	add("staff", "user", "پیشنهاد با آرایشگر منتخب", "خدمت منتخب را با آرایشگر این مجموعه رزرو کن.", "scheduling", 15, nil, Reward{}, false)
	events := [][2]string{{"nowruz", "نوروز"}, {"yalda", "شب یلدا"}, {"chaharshanbe_suri", "چهارشنبه‌سوری"}, {"black_friday", "بلک فرایدی"}, {"valentine", "ولنتاین"}, {"eid", "عید"}, {"summer", "جشنواره تابستانی"}, {"winter", "جشنواره زمستانی"}, {"business_anniversary", "سالگرد مجموعه"}, {"custom_event", "مناسبت دلخواه"}}
	for _, ev := range events {
		add(ev[0], "sparkles", "جشنوارهٔ "+ev[1], "به مناسبت "+ev[1]+"، برای خودت وقت بگذار و از قیمت ویژه استفاده کن.", "seasonal", 35, nil, Reward{}, false)
		out[len(out)-1].NeedsDates = true
		out[len(out)-1].Definition.Visibility.Style = "seasonal"
	}
	add("bundle", "layers", "پکیج ترکیبی", "خدمات منتخب را با هم رزرو کن و تخفیف بگیر.", "creative", 20, nil, Reward{}, false)
	add("addon", "plus", "خدمت مکمل با تخفیف", "در کنار خدمت اصلی، خدمت مکمل را با قیمت ویژه بگیر.", "creative", 30, nil, Reward{}, false)
	add("spend_more", "wallet", "هرچی بیشتر، تخفیف بیشتر", "برای رزرو با حداقل مبلغ تعیین‌شده، قیمت ویژه بگیر.", "creative", 20, []Rule{{Type: "MINIMUM_SPEND", Amount: "5000000"}}, Reward{}, false)
	out[len(out)-1].Definition.Discount.Tiers = []DiscountTier{{Minimum: "5000000", Value: "10"}, {Minimum: "10000000", Value: "15"}, {Minimum: "20000000", Value: "20"}}
	add("limited", "users", "فقط برای چند نفر اول", "فقط بیست رزرو واجد شرایط می‌توانند استفاده کنند.", "creative", 35, nil, Reward{}, false)
	out[len(out)-1].Definition.GlobalLimit = 20
	add("flash", "zap", "تخفیف فوری", "برای مدت کوتاهی فرصت رزرو با قیمت ویژه داری.", "creative", 25, nil, Reward{}, false)
	out[len(out)-1].NeedsDates = true
	add("weekend", "gift", "سورپرایز آخر هفته", "پنجشنبه و جمعه با تخفیف به خودت برس.", "creative", 20, nil, Reward{}, false)
	out[len(out)-1].Definition.Schedule.Weekdays = []int{4, 5}
	out[len(out)-1].Definition.PerCustomerLimit = 10000
	add("appreciation", "heart", "هدیه قدردانی", "یک هدیهٔ اختصاصی برای قدردانی از همراهی تو.", "personal", 25, nil, Reward{}, true)
	out[len(out)-1].Definition.Audience = "assigned"
	out[len(out)-1].Definition.UsagePeriod = "lifetime"
	add("referral", "users", "معرفی دوستان", "پس از اتصال سامانهٔ تأیید معرفی دوستان قابل فعال‌سازی است.", "creative", 20, nil, Reward{}, false)
	out[len(out)-1].Enabled = false
	add("unlock", "key", "باز شدن پیشنهاد جدید", "پس از سه مراجعهٔ انجام‌شده، هدیهٔ تازه‌ای دریافت کن.", "loyalty", 20, nil, Reward{Kind: "visits", Count: 3, ValidDays: 30}, true)
	add("segment", "users", "پیشنهاد برای گروه خاص", "پیشنهاد ویژه برای گروه مشتریانی که مجموعه انتخاب کرده است.", "creative", 20, nil, Reward{}, true)
	out[len(out)-1].Definition.Audience = "segment"
	return out
}
func knownTemplate(id string) bool {
	for _, t := range Templates() {
		if t.ID == id {
			return t.Enabled
		}
	}
	return false
}
