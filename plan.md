# EnebaMart implementation plan

## Scope and decisions

EnebaMart is a focused MVP of a digital game marketplace. The assignment asks for a few features done extensively rather than shallow coverage, so the implementation prioritizes the complete browse → compare offers → cart → sign in → simulated checkout → digital key → order history journey. The backend is Go (the assignment allows Go or PHP) and exposes a small REST API. A JSON datastore in `data/store.json` provides durable local persistence without an external database dependency; it is intentionally easy to explain and replace with MySQL/Postgres later.

The homepage is assembled from `/api/home`, which returns independently sourced hero and content blocks. The React client only consumes their payload and maps product IDs to the catalog. The catalog is filtered and sorted server-side through `/api/products`, with partial and typo-tolerant search using substring matching plus bounded Levenshtein distance. Auth uses bearer session tokens, while cart state is persisted in browser local storage. Checkout is explicitly simulated and creates a delivered order containing seeded digital keys.

## Design

**Design movement:** dark marketplace utility with editorial gaming-magazine contrast (chosen).

**Core principles:** high signal per viewport; dark surfaces make game art and lime actions pop; generous hierarchy for fast scanning; every important action has a clear state.

**Color philosophy:** graphite backgrounds communicate reliability and make the product imagery carry emotion; a single electric lime accent communicates availability, speed and value without competing with game art.

**Layout paradigm:** wide editorial bands on the homepage, then dense catalog surfaces and comparison rows. It favors asymmetric hero composition and horizontal seller comparison over a generic centered dashboard.

**Signature elements:** the lime “play more, pay less” accent; small uppercase catalog labels; seller cards with instant-delivery language and verified-marketplace trust signals.

**Interaction philosophy:** browsing remains one click from any surface; plus buttons add to cart without disrupting the grid; seller comparison keeps the best offer visually obvious; protected actions redirect to sign-in rather than failing silently.

**Animation:** restrained hover lift on cards and subtle color transitions only; no distracting auto motion.

**Typography:** Space Grotesk for display headlines and the wordmark; DM Sans for utility, metadata and body copy.

**Brand essence:** a fast, trusted place for gamers to discover more games for less money — focused, energetic, practical.

**Voice:** direct and confident. Example lines: “Play more. Pay less.” and “Sharp prices, zero compromise.”

**Wordmark:** lowercase “eneba” with a lime “mart” suffix and a small lime terminal mark.

**Signature brand color:** electric lime `#BAFC53`.

## Project structure

- `src/main.tsx`: React shell, route switching, API consumption and customer flows.
- `src/styles.css`: responsive design system, components and layout.
- `server/main.go`: Go REST API, seed catalog, typo-tolerant search, sessions, orders and static-file server.
- `public/manus-routes.json`: source route manifest for the managed preview.
- `Dockerfile`: reproducible frontend build plus statically compiled Go production image.
- `plan.md`, `TODO.md`, `agent-chat-history.md`: assignment review artifacts.
