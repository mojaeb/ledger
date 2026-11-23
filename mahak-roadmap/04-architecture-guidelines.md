# قواعد معماری برای هر قابلیت جدید

> این قواعد از الگوهای فعلی پروژه‌ی شما استخراج شده‌اند. هر فاز باید از آن‌ها پیروی کند تا کد یکدست بماند.

## ۱. بک‌اند (Go)

**جریان استاندارد یک ماژول جدید:**

1. **مدل** در `back/goledger-core/models/<name>.go` (همراه `TenantId`/`BookId` مثل مدل‌های موجود، ایندکس روی کلیدهای جست‌وجو).
2. **ثبت در مهاجرت خودکار**: `goledger-core/services/autoMigrationService.go` (به رفتار فعلی ثبت مدل‌ها نگاه کنید).
3. **اعتبارسنجی** در `goledger-core/validators/` برای ورودی‌های پیچیده.
4. **سرویس** در `goledger-core/services/<name>Service.go` شامل منطق و تراکنش دیتابیس؛ هیچ منطق مالی در کنترلر نباشد.
5. **DTO** در `goledger-core/dtos/` برای ورودی/خروجی غیرمدلی.
6. **کنترلر** در `goledger-api/controllers/<name>Controller.go` با متد `Initialize(router, db)` مثل سایر کنترلرها.
7. **ثبت مسیر** در `goledger-api/app.go` با میدلورها: `TenantMiddleWare`، `MemberMiddleware`، `PolicyMiddleware` و در صورت نیاز `BookMiddleware`.
8. **پیام‌های خطا و ترجمه**: `localization/messageKeys.go` و `data/localization/{fa,en,ar}.json`.
9. **سیاست دسترسی**: افزودن مجوزهای جدید به Casbin (`data/casbin/default_policies.csv` و `policiesController`).
10. **Seed**: در صورت نیاز داده‌ی پیش‌فرض در `data/seeds/general/` (و `pishkhan` اگر مرتبط است).
11. **Swagger**: کامنت‌های `@Summary/@Param/@Success` و بازتولید `docs/`.
12. **تست**: واحد (سرویس)، و برای عملیات مالی تست «توازن سند».

**قواعد حسابداری:**
- هر عملیاتی که اثر مالی دارد از طریق `journalService` سند صادر می‌کند؛ مستقیم در جدول `transactions` ننویسید.
- حساب‌های درگیر از `settings` یا `InvoiceConfig`/`Template` خوانده شوند، نه هاردکد.
- حذف/ویرایش عملیات = حذف/اصلاح سند مرتبط در **یک تراکنش دیتابیس**.
- پس از بسته‌شدن سال مالی (`Book` بسته) هیچ ویرایشی مجاز نیست؛ این را در سرویس بررسی کنید.
- زمان‌ها UTC ذخیره می‌شوند (طبق CHANGELOG) و در UI به جلالی تبدیل می‌شوند.

**API:**
- مسیر: `/api/v1/<resource>`، فعل‌ها استاندارد (GET list، GET id، POST، PUT، DELETE) و `POST /search` برای فیلتر پیچیده، مثل الگوی فعلی.
- پاسخ: ساختار `commons/apiResponse.go` و `ResultSet`/`Pagination`.
- خروجی اکسل/PDF: از `excelize` و زیرساخت gRPC/Proto یا `gofpdf` که الان استفاده می‌شود.

## ۲. فرانت (React)

1. **صفحه** در `front/src/pages/<name>.page.js` (فهرست) و `create-and-update-<name>.page.js` (فرم)، همان‌طور که برای فاکتور/چک است.
2. **کامپوننت‌ها** در `front/src/components/<name>/`؛ از `GeneralList`, `CustomTable`, `FilterDrawer`, `FilterChips`, `DateField`, `PriceField`, `AutocompleteField` موجود استفاده شود، چیز جدید نسازید.
3. **مسیر**: افزودن به `src/pages/routes` و منوی `Nav.component.js`.
4. **سرویس API**: `src/services/` (axios)؛ state با Redux/Saga طبق الگوی فعلی.
5. **ترجمه**: همه‌ی متن‌ها با `t('...')` و کلیدها در `public/locales/{fa,en,ar}`.
6. **RTL**: چیدمان راست‌به‌چپ، اعداد فارسی/انگلیسی طبق تنظیمات، تقویم جلالی.
7. **میانبر کیبورد**: محک‌کاران به F2/F3/F4 عادت دارند؛ برای فرم‌های ورود داده میانبرهای مشابه (ثبت = F3 یا Ctrl+S) در نظر بگیرید.
8. **دسترسی**: مخفی‌کردن دکمه/منو بر اساس سیاست کاربر.

## ۳. پایگاه‌داده

- نام جدول‌ها snake_case و جمع (طبق GORM).
- مهاجرت‌ها فقط افزایشی؛ حذف ستون فقط در نسخه‌ی بعدی با اسکریپت جداگانه.
- هر جدول چندمستاجری: `tenant_id` و در صورت وابستگی به سال مالی `book_id` + ایندکس.
- مبلغ‌ها: فعلاً `float64` است؛ در فاز ۰ تصمیم بگیرید برای مبالغ ریالی به `int64`/decimal مهاجرت شود (خطای گرد کردن در اقساط/حقوق مهم است).

## ۴. نام‌گذاری

| مورد | قاعده | مثال |
|---|---|---|
| مدل | PascalCase مفرد | `Installment` |
| کنترلر | `<Name>Controller` | `InstallmentsController` |
| مسیر | kebab-case جمع | `/installments` |
| صفحه‌ی فرانت | kebab-case + `.page.js` | `installments.page.js` |
| کلید ترجمه | `module.section.key` | `installments.form.title` |

## ۵. مستندسازی

بعد از هر فاز: `CHANGELOG.md`، Swagger، و یک بخش در `docs/` برای قواعد کسب‌وکار.
