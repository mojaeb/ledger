# اجرای تک‌کانتینری Ledger

فرانت React، API GoLedger و PostgreSQL در یک کانتینر شروع می‌شوند. Nginx فرانت و مسیرهای API را روی یک پورت ارائه می‌کند. سرویس مستقل DarikCloud در این بسته قرار ندارد.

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

برنامه روی پورت 8080 سرور و API در مسیر `/v1/` همان آدرس در دسترس است. برای تغییر پورت، `LEDGER_PORT` را تنظیم کنید. اگر پراکسی HTTPS روی خود سرور دارید، `LEDGER_BIND_ADDRESS=127.0.0.1` را تنظیم کنید و پراکسی را به پورت منتشرشده متصل کنید.

مهاجرت‌های دیتابیس در شروع اعمال می‌شوند. دیتابیس تازه بدون دادهٔ نمونه شروع می‌شود. برای ساخت کسب‌وکار و افزودن کاربر مدیر در دیتابیس تازه، درخواست‌های `POST /admin/tenants` و `POST /admin/tenants/{id}/members` را با Basic Auth و مقادیر `ADMIN_USERNAME` و `ADMIN_PASSWORD` بفرستید. برای اینکه همان مدیر بتواند در فرانت وارد شود، او را با نام `ADMIN_USERNAME` و نقش `admin` به کسب‌وکار اضافه کنید. مستندات API از مسیر `/swagger/index.html` در دسترس‌اند. برای محیط آزمایشی، `DB_SEED=true` داده‌های نمونهٔ مخزن را فعال می‌کند.

## داده‌ها و بررسی وضعیت

PostgreSQL و بکاپ‌ها در volumeهای `postgres-data` و `ledger-backups` می‌مانند. `docker compose down` این volumeها را حفظ می‌کند. گزینهٔ `--volumes` آن‌ها را حذف می‌کند. برای تغییر رمز PostgreSQL پس از اولین راه‌اندازی، رمز نقش دیتابیس و مقدار `DB_PASSWORD` را هماهنگ کنید.

```sh
docker compose logs -f ledger
curl -fsS http://127.0.0.1:8080/ready
```
