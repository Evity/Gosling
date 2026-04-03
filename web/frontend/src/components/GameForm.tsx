import { useState } from 'react';
import { CreateGameRequest } from '../types/game';

interface GameFormProps {
  initialData?: Partial<CreateGameRequest>;
  onSubmit: (data: CreateGameRequest) => void;
  onCancel: () => void;
  isEdit?: boolean;
}

export function GameForm({ initialData, onSubmit, onCancel, isEdit = false }: GameFormProps) {
  const [formData, setFormData] = useState<CreateGameRequest>({
    id: initialData?.id || '',
    name: initialData?.name || '',
    description: initialData?.description || '',
    developer: initialData?.developer || '',
    publisher: initialData?.publisher || '',
    genres: initialData?.genres || [],
    tags: initialData?.tags || [],
  });

  const [genresInput, setGenresInput] = useState(initialData?.genres?.join(', ') || '');
  const [tagsInput, setTagsInput] = useState(initialData?.tags?.join(', ') || '');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit({
      ...formData,
      genres: genresInput.split(',').map(s => s.trim()).filter(Boolean),
      tags: tagsInput.split(',').map(s => s.trim()).filter(Boolean),
    });
  };

  return (
    <form className="game-form" onSubmit={handleSubmit}>
      <h2>{isEdit ? '编辑游戏' : '添加游戏'}</h2>
      
      <div className="form-group">
        <label htmlFor="id">游戏ID (Steam App ID)</label>
        <input
          type="text"
          id="id"
          value={formData.id}
          onChange={(e) => setFormData({ ...formData, id: e.target.value })}
          disabled={isEdit}
          required
          placeholder="例如: 730"
        />
      </div>

      <div className="form-group">
        <label htmlFor="name">游戏名称</label>
        <input
          type="text"
          id="name"
          value={formData.name}
          onChange={(e) => setFormData({ ...formData, name: e.target.value })}
          required
          placeholder="例如: Counter-Strike 2"
        />
      </div>

      <div className="form-group">
        <label htmlFor="description">描述</label>
        <textarea
          id="description"
          value={formData.description}
          onChange={(e) => setFormData({ ...formData, description: e.target.value })}
          rows={3}
          placeholder="游戏描述..."
        />
      </div>

      <div className="form-row">
        <div className="form-group">
          <label htmlFor="developer">开发商</label>
          <input
            type="text"
            id="developer"
            value={formData.developer}
            onChange={(e) => setFormData({ ...formData, developer: e.target.value })}
            placeholder="例如: Valve"
          />
        </div>

        <div className="form-group">
          <label htmlFor="publisher">发行商</label>
          <input
            type="text"
            id="publisher"
            value={formData.publisher}
            onChange={(e) => setFormData({ ...formData, publisher: e.target.value })}
            placeholder="例如: Valve"
          />
        </div>
      </div>

      <div className="form-group">
        <label htmlFor="genres">类型 (逗号分隔)</label>
        <input
          type="text"
          id="genres"
          value={genresInput}
          onChange={(e) => setGenresInput(e.target.value)}
          placeholder="例如: Action, FPS, Multiplayer"
        />
      </div>

      <div className="form-group">
        <label htmlFor="tags">标签 (逗号分隔)</label>
        <input
          type="text"
          id="tags"
          value={tagsInput}
          onChange={(e) => setTagsInput(e.target.value)}
          placeholder="例如: Competitive, Free to Play"
        />
      </div>

      <div className="form-actions">
        <button type="button" className="btn btn-secondary" onClick={onCancel}>
          取消
        </button>
        <button type="submit" className="btn btn-primary">
          {isEdit ? '保存' : '添加'}
        </button>
      </div>
    </form>
  );
}
