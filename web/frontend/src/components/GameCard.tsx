import { Game } from '../types/game';

interface GameCardProps {
  game: Game;
  onEdit: (game: Game) => void;
  onDelete: (id: string) => void;
  onUpdatePrice: (game: Game) => void;
}

export function GameCard({ game, onEdit, onDelete, onUpdatePrice }: GameCardProps) {
  const formatPrice = (price?: { price: number; currency: string }) => {
    if (!price) return '暂无价格';
    if (price.price === 0) return '免费';
    return `${price.currency} ${price.price.toFixed(2)}`;
  };

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('zh-CN');
  };

  return (
    <div className="game-card">
      <div className="game-card-header">
        <h3 className="game-title">{game.name}</h3>
        {game.is_on_sale && <span className="sale-badge">促销中</span>}
      </div>
      
      <p className="game-description">{game.description || '暂无描述'}</p>
      
      <div className="game-meta">
        <div className="meta-item">
          <span className="meta-label">开发商:</span>
          <span className="meta-value">{game.developer || '-'}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">发行商:</span>
          <span className="meta-value">{game.publisher || '-'}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">价格:</span>
          <span className="meta-value price">{formatPrice(game.current_price)}</span>
        </div>
      </div>

      {game.genres && game.genres.length > 0 && (
        <div className="game-tags">
          {game.genres.map((genre) => (
            <span key={genre} className="tag genre-tag">{genre}</span>
          ))}
        </div>
      )}

      {game.tags && game.tags.length > 0 && (
        <div className="game-tags">
          {game.tags.map((tag) => (
            <span key={tag} className="tag">{tag}</span>
          ))}
        </div>
      )}

      <div className="game-footer">
        <span className="update-time">更新于: {formatDate(game.updated_at)}</span>
        <div className="game-actions">
          <button className="btn btn-sm" onClick={() => onUpdatePrice(game)}>💰 价格</button>
          <button className="btn btn-sm" onClick={() => onEdit(game)}>✏️ 编辑</button>
          <button className="btn btn-sm btn-danger" onClick={() => onDelete(game.id)}>🗑️ 删除</button>
        </div>
      </div>
    </div>
  );
}
