import { Game, GameListResponse, CreateGameRequest, UpdatePriceRequest } from '../types/game';

const API_BASE = '/api/v1';

class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
    this.name = 'ApiError';
  }
}

async function handleResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const text = await response.text();
    throw new ApiError(response.status, text || response.statusText);
  }
  return response.json();
}

export const gameApi = {
  async list(params?: { page?: number; page_size?: number; keyword?: string; genre?: string }): Promise<GameListResponse> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', String(params.page));
    if (params?.page_size) searchParams.set('page_size', String(params.page_size));
    if (params?.keyword) searchParams.set('keyword', params.keyword);
    if (params?.genre) searchParams.set('genre', params.genre);
    
    const url = `${API_BASE}/games${searchParams.toString() ? '?' + searchParams.toString() : ''}`;
    const response = await fetch(url);
    return handleResponse<GameListResponse>(response);
  },

  async get(id: string): Promise<Game> {
    const response = await fetch(`${API_BASE}/games/${id}`);
    return handleResponse<Game>(response);
  },

  async create(data: CreateGameRequest): Promise<Game> {
    const response = await fetch(`${API_BASE}/games`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    return handleResponse<Game>(response);
  },

  async update(id: string, data: Partial<CreateGameRequest>): Promise<Game> {
    const response = await fetch(`${API_BASE}/games/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    return handleResponse<Game>(response);
  },

  async delete(id: string): Promise<void> {
    const response = await fetch(`${API_BASE}/games/${id}`, {
      method: 'DELETE',
    });
    if (!response.ok) {
      throw new ApiError(response.status, response.statusText);
    }
  },

  async updatePrice(id: string, data: UpdatePriceRequest): Promise<Game> {
    const response = await fetch(`${API_BASE}/games/${id}/price`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    return handleResponse<Game>(response);
  },

  async syncFromSteam(id: string): Promise<Game> {
    const response = await fetch(`${API_BASE}/games/${id}/sync`, {
      method: 'POST',
    });
    return handleResponse<Game>(response);
  },

  async getOnSale(): Promise<GameListResponse> {
    const response = await fetch(`${API_BASE}/games/on-sale`);
    return handleResponse<GameListResponse>(response);
  },

  async getTopRated(): Promise<GameListResponse> {
    const response = await fetch(`${API_BASE}/games/top-rated`);
    return handleResponse<GameListResponse>(response);
  },
};

export async function healthCheck(): Promise<{ status: string; time: string }> {
  const response = await fetch('/health');
  return handleResponse(response);
}
