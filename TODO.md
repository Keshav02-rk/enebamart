# EnebaMart delivery checklist

- [x] **Store catalog:** visitors can browse the seeded product catalog, narrow by platform, region and maximum price, change ordering, and search by name.
- [x] **Homepage composition:** the landing page requests hero, trending and deal blocks from `/api/home`; the frontend renders the returned block data and resolves product IDs against the catalog.
- [x] **Search:** the global header search is available from every route, accepts partial names, and the Go backend also accepts bounded spelling mistakes.
- [x] **Product page:** each product has metadata, description, rating, image, region/platform details and multiple seller offers with prices, seller ratings and instant-delivery labels.
- [x] **Cart and checkout:** products can be added from cards and offer rows, cart state persists in local storage, totals are calculated, and signed-in checkout creates a delivered order through the API.
- [x] **Authentication:** registration and sign-in work through the Go API; protected checkout and order history require a bearer session.
- [x] **Digital key delivery:** completed orders return the purchased offer key and the account library displays it.
- [x] **Eneba-inspired styling:** dark graphite surfaces, vivid lime actions, strong display typography, marketplace cards, seller comparison rows and responsive layouts are implemented.
- [x] **Technical requirements:** React + TypeScript frontend, Go REST backend, JSON datastore, route manifest, production Dockerfile and managed preview runtime are included.
- [x] **Validation:** frontend production build, Go compile check, route/API HTTP checks, search, registration, checkout and order-history smoke tests pass.
