# Frontend (React + Vite)

This folder contains the dashboard UI for `01cloud-status`.

## Scripts

- `npm run dev` - start local dev server
- `npm run build` - build production assets
- `npm run preview` - preview built assets
- `npm run lint` - run ESLint

## Local setup

1. Install dependencies:

   - `npm ci`

2. Run development server:

   - `npm run dev`

3. Build production artifacts:

   - `npm run build`

The backend serves the generated files from `frontend/dist`.

`frontend/dist` is build output and should not be committed. Rebuild it locally with `npm run build` when needed.

## Security checks

- `npm audit --audit-level=high`

## License

Apache-2.0 (see repository [LICENSE](../LICENSE)).
