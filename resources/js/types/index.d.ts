// The props every page gets from the server.

export interface User {
    id: number;
    name: string;
    email: string;
}

export interface Auth {
    user: User | null;
}

export interface SharedData {
    app: string;
    auth: Auth;
    flash: { status: string };
    errors: Record<string, string>;
    old: Record<string, string>;
    [key: string]: unknown;
}
