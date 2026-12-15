package auth

func (s *Service) HashNIN(nin string) string {
	return hashCode(nin, s.secret)
}

func (s *Service) HashCode(code string) string {
	return hashCode(code, s.secret)
}

func (s *Service) NewNetworkID() string {
	return newNetworkID()
}
