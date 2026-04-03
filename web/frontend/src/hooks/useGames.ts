import { useState, useEffect, useCallback } from 'react';
import { Game, GameListResponse } from '../types/game';
import { gameApi } from '../api/gameApi';

interface UseGamesParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  genre?: string;
}

interface UseGamesReturn {
  games: Game[];
  total: number;
  totalPages: number;
  loading: boolean;
  error: string | null;
  refetch: () => void;
}

export function useGames(params: UseGamesParams = {}): UseGamesReturn {
  const [data, setData] = useState<GameListResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchGames = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await gameApi.list({
        page: params.page,
        page_size: params.pageSize,
        keyword: params.keyword,
        genre: params.genre,
      });
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch games');
    } finally {
      setLoading(false);
    }
  }, [params.page, params.pageSize, params.keyword, params.genre]);

  useEffect(() => {
    fetchGames();
  }, [fetchGames]);

  return {
    games: data?.games || [],
    total: data?.total || 0,
    totalPages: data?.total_pages || 0,
    loading,
    error,
    refetch: fetchGames,
  };
}
