# اجرای تک‌کانتینری Ledger

فرانت React، API GoLedger و PostgreSQL در یک کانتینر اجرا می‌شوند. Go فرانت و API را روی یک پورت ارائه می‌کند. در Nginx Proxy Manager، مقصد Proxy Host را روی HTTP، آدرس سرور قابل‌دسترسی از کانتینر پراکسی و پورت منتشرشدهٔ Ledger (پیش‌فرض 8085) تنظیم کنید. تولید PDF سمت سرور در این ایمیج در دسترس نیست.

## راه‌اندازی روی سرور لینوکسی

در ریشهٔ مخزن فایل تنظیمات را بسازید.

```sh
cp .env.docker.example .env
```

در `.env` برای `DB_PASSWORD`، `JWT_SIGN_KEY` و `ADMIN_PASSWORD` سه مقدار قوی و مستقل تنظیم کنید. برای هر مقدار می‌توانید از خروجی جداگانهٔ `openssl rand -hex 32` استفاده کنید. سپس اجرا کنید.

```sh
docker compose up -d --build
docker compose ps
```

ایمیج‌های پایه به‌صورت پیش‌فرض از Docker Hub دریافت می‌شوند. مرحلهٔ ساخت Go مستقیماً از ایمیج `golang:1.27.4` مطابق `go.mod` استفاده می‌کند. اگر Docker Hub روی سرور خطای `403` می‌دهد، برای همین ساخت می‌توانید `BASE_IMAGE_REGISTRY=docker.kernel.ir/library docker compose build ledger` را اجرا کنید.

برنامه روی پورت 8085 سرور و API در مسیر `/v1/` همان آدرس در دسترس است. پورت PostgreSQL فقط داخل کانتینر استفاده می‌شود. برای تغییر پورت وب، `LEDGER_PORT` را تنظیم کنید. اگر فایل `.env` را قبلاً ساخته‌اید، مقدار آن را به `LEDGER_PORT=8085` تغییر دهید. پیش از اجرا، با `ss -ltn 'sport = :8085'` بررسی کنید که فرایند دیگری روی سرور به آن پورت گوش نمی‌دهد.

مهاجرت‌های دیتابیس در شروع اعمال می‌شوند. دیتابیس تازه بدون دادهٔ نمونه شروع می‌شود. برای ساخت کسب‌وکار و افزودن کاربر مدیر در دیتابیس تازه، درخواست‌های `POST /admin/tenants` و `POST /admin/tenants/{id}/members` را با Basic Auth و مقادیر `ADMIN_USERNAME` و `ADMIN_PASSWORD` بفرستید. برای اینکه همان مدیر بتواند در فرانت وارد شود، او را با نام `ADMIN_USERNAME` و نقش `admin` به کسب‌وکار اضافه کنید. مستندات API از مسیر `/swagger/index.html` در دسترس‌اند. برای محیط آزمایشی، `DB_SEED=true` داده‌های نمونهٔ مخزن را فعال می‌کند.

## استقرار بدون دسترسی سرور به رجیستری

اگر سرور هنگام دریافت ایمیج‌های پایه `403 Forbidden` می‌گیرد، ایمیج نهایی را روی ماشین دیگری که Docker و دسترسی به رجیستری دارد بسازید. فرمان زیر برای سرور `x86_64` است. برای سرور `aarch64` مقدار `--platform` را به `linux/arm64` تغییر دهید. معماری سرور را با `uname -m` بررسی کنید.

```sh
docker build --platform linux/amd64 -t ledger:local .
docker image save -o ledger-image.tar ledger:local
```

آرشیو `ledger-image.tar` و نسخهٔ تازهٔ `compose.yaml` را به پوشهٔ پروژه روی سرور منتقل کنید. فایل `.env` روی سرور می‌ماند و اطلاعات ورود هنگام اجرا از آن خوانده می‌شود. از همان پوشه اجرا کنید.

```sh
docker image load -i ledger-image.tar
docker compose up -d --no-build --pull never
docker compose ps
```

## داده‌ها و بررسی وضعیت

PostgreSQL و بکاپ‌ها در volumeهای `postgres-data` و `ledger-backups` می‌مانند. `docker compose down` این volumeها را حفظ می‌کند. گزینهٔ `--volumes` آن‌ها را حذف می‌کند. برای تغییر رمز PostgreSQL پس از اولین راه‌اندازی، رمز نقش دیتابیس و مقدار `DB_PASSWORD` را هماهنگ کنید.

```sh
docker compose logs -f ledger
curl -fsS http://127.0.0.1:8085/ready
```
