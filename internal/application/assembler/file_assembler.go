package assembler

import (
	"GList/internal/application/dto"
	"GList/internal/domain/platform"
)

func FileDTO(file platform.File) dto.FileDTO {
	return dto.FileDTO{ID: file.ID, Name: file.Name, Size: file.Size, CreatedAt: file.CreatedAt}
}
