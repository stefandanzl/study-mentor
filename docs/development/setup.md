# Setup

## Local Development
1. Start PocketBase: `cd pocketbase && go run . serve`
2. Start SvelteKit: `cd sveltekit && npm run dev`
3. Access both at `localhost:5173`

## Docker
```bash
docker build . -t study-mentor:latest
docker run -p 8090:8090 -v ./pb_data:/app/pb_data study-mentor:latest
```