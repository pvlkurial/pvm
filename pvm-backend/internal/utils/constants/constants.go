package constants

const (
	NadeoTokenURL                  = "https://prod.trackmania.core.nadeo.online/v2/authentication/token/basic"
	LeaderboardURL                 = "https://live-services.trackmania.nadeo.live/api/token/leaderboard/group/Personal_Best/map/"
	NadeoRefreshURL                = "https://prod.trackmania.core.nadeo.online/v2/authentication/token/refresh"
	TokenExpirationBufferInMinutes = 1
	NadeoServices                  = "NadeoServices"
	NadeoLiveServices              = "NadeoLiveServices"
	RecordsPerRequest              = 100
	MaxRecordsPerTrack             = 10000 // Nadeo serves no records past this
	FetchIntervalDelayInSeconds    = 10
	NameRefreshIntervalInSeconds   = 60
	NameRefreshMinAgeInHours       = 24
	NadeoOAuthTokenURL             = "https://api.trackmania.com/api/access_token"
	NadeoAPIBaseURL                = "https://api.trackmania.com/api"
	MaxPlayerNamesPerRequest       = 50 // Trackmania rejects larger requests
	GetMapRecordByAccountURL       = "https://prod.trackmania.core.nadeo.online/v2/mapRecords/"
	PatreonAuthorizeURL            = "https://www.patreon.com/oauth2/authorize"
	PatreonTokenURL                = "https://www.patreon.com/api/oauth2/token"
	PatreonIdentityURL             = "https://www.patreon.com/api/oauth2/v2/identity"
)
