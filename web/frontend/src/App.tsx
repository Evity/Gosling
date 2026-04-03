import { useState, useCallback } from 'react';
import { useGames } from './hooks/useGames';
import { GameCard } from './components/GameCard';
import { GameForm } from './components/GameForm';
import { PriceModal } from './components/PriceModal';
import { Game, CreateGameRequest, UpdatePriceRequest } from './types/game';
import { gameApi } from './api/gameApi';
import './App.css';

function App() {
  const [page, setPage] = useState(1);
  const [keyword, setKeyword] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [editGame, setEditGame] = useState<Game | null>(null);
  const [priceGame, setPriceGame] = useState<Game | null>(null);
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const { games, total, totalPages, loading, error, refetch } = useGames({
    page,
    pageSize: 12,
    keyword,
  });

  const showMessage = useCallback((type: 'success' | 'error', text: string) => {
    setMessage({ type, text });
    setTimeout(() => setMessage(null), 3000);
  }, []);

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    setKeyword(searchInput);
    setPage(1);
  };

  const handleCreate = async (data: CreateGameRequest) => {
    try {
      await gameApi.create(data);
      showMessage('success', '游戏添加成功');
      setShowForm(false);
      refetch();
    } catch (err) {
      showMessage('error', err instanceof Error ? err.message : '添加失败');
    }
  };

  const handleEdit = async (data: CreateGameRequest) => {
    if (!editGame) return;
    try {
      await gameApi.update(editGame.id, data);
      showMessage('success', '游戏更新成功');
      setEditGame(null);
      refetch();
    } catch (err) {
      showMessage('error', err instanceof Error ? err.message : '更新失败');
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm('确定要删除这个游戏吗？')) return;
    try {
      await gameApi.delete(id);
      showMessage('success', '游戏删除成功');
      refetch();
    } catch (err) {
      showMessage('error', err instanceof Error ? err.message : '删除失败');
    }
  };

  const handleUpdatePrice = async (id: string, data: UpdatePriceRequest) => {
    try {
      await gameApi.updatePrice(id, data);
      showMessage('success', '价格更新成功');
      setPriceGame(null);
      refetch();
    } catch (err) {
      showMessage('error', err instanceof Error ? err.message : '价格更新失败');
    }
  };

  return (
    <div className="app">
      <header className="header">
        <div className="header-content">
          <h1>🎮 Gosling</h1>
          <p>游戏数据聚合平台</p>
        </div>
      </header>

      <main className="main">
        {message && (
          <div className={`message message-${message.type}`}>
            {message.text}
          </div>
        )}

        <div className="toolbar">
          <form className="search-form" onSubmit={handleSearch}>
            <input
              type="text"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              placeholder="搜索游戏..."
              className="search-input"
            />
            <button type="submit" className="btn btn-primary">🔍 搜索</button>
          </form>
          <button className="btn btn-success" onClick={() => setShowForm(true)}>
            ➕ 添加游戏
          </button>
        </div>

        {loading && <div className="loading">加载中...</div>}
        {error && <div className="error">错误: {error}</div>}

        {!loading && !error && (
          <>
            <div className="stats">
              共 {total} 个游戏 | 第 {page} / {totalPages} 页
            </div>

            <div className="game-grid">
              {games.map((game) => (
                <GameCard
                  key={game.id}
                  game={game}
                  onEdit={setEditGame}
                  onDelete={handleDelete}
                  onUpdatePrice={setPriceGame}
                />
              ))}
            </div>

            {games.length === 0 && (
              <div className="empty">暂无游戏数据，点击"添加游戏"开始</div>
            )}

            {totalPages > 1 && (
              <div className="pagination">
                <button
                  className="btn"
                  onClick={() => setPage(p => Math.max(1, p - 1))}
                  disabled={page === 1}
                >
                  上一页
                </button>
                <span className="page-info">
                  {page} / {totalPages}
                </span>
                <button
                  className="btn"
                  onClick={() => setPage(p => Math.min(totalPages, p + 1))}
                  disabled={page === totalPages}
                >
                  下一页
                </button>
              </div>
            )}
          </>
        )}
      </main>

      {showForm && (
        <div className="modal-overlay" onClick={() => setShowForm(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <GameForm
              onSubmit={handleCreate}
              onCancel={() => setShowForm(false)}
            />
          </div>
        </div>
      )}

      {editGame && (
        <div className="modal-overlay" onClick={() => setEditGame(null)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <GameForm
              initialData={editGame}
              onSubmit={handleEdit}
              onCancel={() => setEditGame(null)}
              isEdit
            />
          </div>
        </div>
      )}

      {priceGame && (
        <PriceModal
          game={priceGame}
          onSubmit={handleUpdatePrice}
          onCancel={() => setPriceGame(null)}
        />
      )}

      <footer className="footer">
        <p>Gosling - 基于 DDD 架构的游戏数据聚合服务</p>
      </footer>
    </div>
  );
}

export default App;
