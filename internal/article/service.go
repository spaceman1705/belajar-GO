package article

type ArticleService interface {
	GetAll() ([]Article, error)
	GetByID(id uint) (Article, error)
	GetWithFields(param ArticlePaginationParams) (PaginationArticleResponse, error)
}

type articleService struct {
	repo ArticleRepository
}

func NewArticleService(repo ArticleRepository) ArticleService {
	return &articleService{repo: repo}
}

func (s *articleService) GetAll() ([]Article, error) {
	return s.repo.FindAll()
}

func (s *articleService) GetByID(id uint) (Article, error) {
	return s.repo.FindByID(id)
}

func (s *articleService) GetWithFields(param ArticlePaginationParams) (PaginationArticleResponse, error) {
	// panggil repo untuk ambil data dan total count
	articles, totalData, err := s.repo.FindWithFields(param)
	if err != nil {
		return PaginationArticleResponse{}, err
	}

	totalPage := 0
	//hitung total page jika fitur pagination digunakan
	if param.Page > 0 && param.Limit > 0 {
		totalPage = int((totalData + int64(param.Limit) - 1) / int64(param.Limit))
	}

	return PaginationArticleResponse{
		Data:      articles,
		TotalData: totalData,
		TotalPage: totalPage,
		Page:      param.Page,
		Limit:     param.Limit,
	}, nil
}
