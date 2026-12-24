const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

export const AUTH_LOGIN_URL = `${API_BASE_URL}/auth/login`;
export const AUTH_SIGNUP_URL = `${API_BASE_URL}/auth/signup`;
export const AUTH_LOGOUT_URL = `${API_BASE_URL}/auth/logout`;
