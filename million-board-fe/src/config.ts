console.log("App Mode:", import.meta.env.VITE_APP_MODE);

export const CONFIG = {
    BACKEND_URL: import.meta.env.VITE_APP_MODE === "remote" ? "https://game.ziyadblog.org/api" : "http://localhost:7777",
};
