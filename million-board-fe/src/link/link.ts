
export class Link {

    url: string
    token: string
    Name: string
    // kept in memory to login again when the token expires
    private password: string
    Team: string
    Ready: boolean = false
    private pendingLogin?: Promise<void>
    private headers: { "Content-Type": string, "Authorization": string }

    constructor(name: string, password: string, url: string) {
        this.url = url;
        this.Name = name;
        this.password = password;
        this.headers = {
            "Content-Type": "application/json",
            "Authorization": "EMPTY",
        };
    }

    /**
     * Attempts to register (if needed), login, and verify the user.
     * Throws an error if any step fails.
     */
    async initialize(): Promise<void> {
        // 1. Try to register first (fails silently if already exists, handled by login)
        await this.register().catch((err: Error) => {
            if (err.message === "TOO_MANY_ATTEMPTS") throw err;
            /* skip registration errors like 'already exists' */
        });

        // 2. Login
        await this.login();

        // 3. Verify and get player data (Team, etc)
        const data = await this.verify();
        if (data && data.Team) {
            this.Team = data.Team;
            this.Ready = true;
            console.log(`Link initialized for ${this.Name} on team ${this.Team}`);
        } else {
            throw new Error("Failed to verify player data");
        }
    }

    private async register() {
        const resp = await fetch(`${this.url}/auth/register`, {
            method: "POST",
            headers: this.headers,
            body: JSON.stringify({
                Name: this.Name,
                Password: this.password
            })
        });

        if (!resp.ok) {
            const text = await resp.text();
            if (resp.status === 429) {
                throw new Error("TOO_MANY_ATTEMPTS");
            }
            throw new Error(text || `failed to register user ${this.Name}`);
        }
    }

    private async login() {
        const resp = await fetch(`${this.url}/auth/login`, {
            method: "POST",
            headers: this.headers,
            body: JSON.stringify({
                Name: this.Name,
                Password: this.password,
            })
        });

        if (!resp.ok) {
            const text = await resp.text();
            if (resp.status === 401) {
                throw new Error("AUTH_FAILED");
            }
            if (resp.status === 429) {
                throw new Error("TOO_MANY_ATTEMPTS");
            }
            throw new Error(text || `failed to login user ${this.Name}`);
        }

        const data = await resp.json() as { value: string };
        this.token = data.value;
        this.headers.Authorization = this.token;
    }

    /**
     * Sends an authorized POST request. Tokens expire while playing, so if the
     * server rejects ours we login again and retry once.
     */
    private async post(path: string, body: string): Promise<Response> {
        const token = this.token;
        const send = () => fetch(`${this.url}${path}`, { method: "POST", headers: this.headers, body });

        const resp = await send();
        if (resp.status !== 401) return resp;

        // parallel requests share the same login
        if (this.token === token) {
            this.pendingLogin ??= this.login().finally(() => { this.pendingLogin = undefined; });
            await this.pendingLogin;
        }
        return send();
    }

    private async verify(): Promise<any> {
        const resp = await fetch(`${this.url}/auth/verify`, {
            method: "GET",
            headers: this.headers
        });

        if (!resp.ok) {
            throw new Error("Verification failed");
        }

        return resp.json();
    }

    async getUpdatedGrid(frustum: { x: number, y: number, width: number, height: number })
        :
        Promise<{ cells: Uint8Array, frustum: { x: number, y: number, width: number, height: number } }> {
        const body = JSON.stringify(frustum);
        const resp = await this.post("/game/getUpdatedGrid", body);


        if (resp.ok) {
            return {
                cells: new Uint8Array(await resp.arrayBuffer()),
                frustum: frustum
            }
        }

        return {} as { cells: Uint8Array, frustum: { x: number, y: number, width: number, height: number } };
    }

    static async getSnapshotGrid(url: string) {
        const resp = await fetch(`${url}/game/getGridSnapshot`, {
            method: "GET",
        });

        if (resp.ok) {
            return {
                cells: new Uint8Array(await resp.arrayBuffer()),
                frustum: {
                    x: 0,
                    y: 0,
                    width: 729,
                    height: 729
                }
            }
        }

        return {} as { cells: Uint8Array, frustum: { x: number, y: number, width: number, height: number } };
    }

    async playCell(x: number, y: number): Promise<{ Success: boolean, Message: string, PlaysRemaining: number }> {
        const resp = await this.post("/game/playCell", JSON.stringify({ X: x, Y: y }));

        return await resp.json();
    }

    static async ping(url: string): Promise<boolean> {
        try {
            const resp = await fetch(`${url}/ping`, { method: "GET" });
            return resp.status === 200;
        } catch (e) {
            return false;
        }
    }

}