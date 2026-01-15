# Freelance Platform Frontend

A React frontend application built with Vite to showcase the freelance platform backend API, including chat and video call functionality.

## Features

- **Authentication**: User registration and login
- **Project Management**: Create, view, and manage projects
- **Chat**: Real-time chat using GetStream Chat
- **Video/Audio Calls**: Video and audio calls using GetStream Video

## Setup

1. Install dependencies:
```bash
npm install --legacy-peer-deps
```

Note: The `--legacy-peer-deps` flag is required due to peer dependency version conflicts in the GetStream Video SDK. This is a known issue and doesn't affect functionality.

2. Create a `.env` file (optional, defaults to localhost:8080):
```env
VITE_API_URL=http://localhost:8080/api
```

3. Start the development server:
```bash
npm run dev
```

The app will be available at `http://localhost:3000`

## Usage

### Happy Path Flow

1. **Register/Login**: Create an account as either a client or freelancer
2. **Create Project** (Client): Create a new project with details
3. **View Projects**: Browse available projects
4. **Create Chat Channel**: From project detail page, create a chat channel
5. **Chat**: Open chat to communicate with project members
6. **Start Call**: Start a video or audio call with project members

## Tech Stack

- React 18
- Vite
- React Router
- Axios
- Stream Chat React
- Stream Video React

## Project Structure

```
src/
  ├── api/          # API client and endpoints
  ├── components/   # Reusable components
  ├── contexts/     # React contexts (Auth)
  ├── pages/        # Page components
  └── main.jsx      # Entry point
```
