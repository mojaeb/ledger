# Ledger React client

The frontend is a React 18 application built with Vite.

## Local development

1. Install dependencies with `npm ci` (or `yarn install`).
2. Copy `.env.example` to `.env.development.local` and set `VITE_API` to the backend URL.
3. Start the development server with `npm run dev`.
4. Create a production build with `npm run build` and preview it with `npm run preview`.

`VITE_*` variables are embedded in browser assets and are visible to every user. Store public configuration such as the API URL there; never put passwords, signing keys, or other secrets in frontend environment files.
