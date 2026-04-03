export interface PriceInfo {
  price: number;
  currency: string;
  time: string;
}

export interface Game {
  id: string;
  name: string;
  description: string;
  developer: string;
  publisher: string;
  genres: string[];
  tags: string[];
  current_price?: PriceInfo;
  price_histories?: PriceInfo[];
  is_on_sale: boolean;
  rating?: number;
  updated_at: string;
}

export interface GameListResponse {
  games: Game[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface CreateGameRequest {
  id: string;
  name: string;
  description?: string;
  developer?: string;
  publisher?: string;
  genres?: string[];
  tags?: string[];
}

export interface UpdatePriceRequest {
  price: number;
  currency: string;
}
