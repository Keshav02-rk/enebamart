# EnebaMart

A focused Eneba-inspired digital game marketplace built for the Eneba Internship Assignment 2027.

## What is included

- React + TypeScript frontend with responsive Eneba-style UI
- Go REST API (assignment permits Go or PHP)
- JSON persistence in `data/store.json`
- Homepage blocks returned by backend API
- Catalog filters, sorting, partial and typo-tolerant search
- Product pages with multiple seller offers
- Local-storage cart and simulated payment
- Registration, sign-in, protected checkout and order history
- Delivered digital keys shown in the account library

## Run locally

```bash
npm install
npm run build
go run ./server
```

Open `http://localhost:3000`. The Go server serves the compiled `dist` folder and exposes `/api/*` endpoints. Set `PORT` to change the port.

For a quick demo, create an account with any email and password, add a game to the cart, then complete the simulated checkout. The order history page displays the delivered key.

## API highlights

- `GET /api/home`
- `GET /api/products?q=&platform=&region=&max=&sort=`
- `GET /api/products/:id`
- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/checkout` (Bearer token required)
- `GET /api/orders` (Bearer token required)

See `plan.md` for architecture/design decisions and `agent-chat-history.md` for the AI-assisted development log.
