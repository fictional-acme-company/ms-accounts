package accountservice

type Account struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Nickname string `json:"nickname"`
	Balance  string `json:"balance"`
}

type Service interface {
	ListAccounts() []Account
}

type InMemoryService struct {
	accounts []Account
}

func NewInMemoryService() *InMemoryService {
	return &InMemoryService{
		accounts: []Account{
			{ID: "acct-checking-001", Type: "checking", Nickname: "Everyday Checking", Balance: "$8,420.19"},
			{ID: "acct-savings-104", Type: "savings", Nickname: "High Yield Savings", Balance: "$24,880.73"},
			{ID: "acct-card-778", Type: "card", Nickname: "Rewards Card", Balance: "$1,204.40"},
		},
	}
}

func (s *InMemoryService) ListAccounts() []Account {
	accounts := make([]Account, len(s.accounts))
	copy(accounts, s.accounts)
	return accounts
}
