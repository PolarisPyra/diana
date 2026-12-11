// Package chuniconst is a port of titles/chuni/const.py.
//
// Name mapping (Python -> Go):
//
//	ChuniConstants.GAME_CODE / GAME_CODE_NEW / GAME_CODE_INT / GAME_CODE_CN -> GameCode / GameCodeNew / GameCodeInt / GameCodeCn
//	ChuniConstants.CONFIG_NAME                -> ConfigName
//	ChuniConstants.VER_CHUNITHM_<X>           -> VerChunithm<X> (VER_CHUNITHM_NEW_PLUS -> VerChunithmNewPlus,
//	                                             VER_CHUNITHM_X_VERSE_X -> VerChunithmXVerseX)
//	ChuniConstants.VERSION_NAMES              -> VersionNames
//	ChuniConstants.SCORE_RANK_INTERVALS_OLD   -> ScoreRankIntervalsOld ([]ScoreRankInterval{Score, Rank})
//	ChuniConstants.SCORE_RANK_INTERVALS_NEW   -> ScoreRankIntervalsNew
//	ChuniConstants.game_ver_to_string(ver)    -> GameVerToString(ver)
//	<EnumClass>.<MEMBER>                      -> <EnumClass><Member> (ItemKind.MUSIC_UNLOCK -> ItemKindMusicUnlock,
//	                                             MapAreaConditionType.RANK_SSSP -> MapAreaConditionTypeRankSssp,
//	                                             MapAreaConditionLogicalOperator.AND -> MapAreaConditionLogicalOperatorAnd)
//	<EnumClass>.<MEMBER>.value                -> the constant itself (untyped integer constants, usable as int/int64)
//	<EnumClass>.<MEMBER>.name / <EnumClass>(v) -> <EnumClass>Names[v] (map[int64]string; missing key = ValueError)
//
// Enum classes ported: MapAreaConditionType, LinkedVerseUnlockConditionType, MapAreaConditionLogicalOperator, AvatarCategory, ItemKind, FavoriteItemKind, IdlistType, EventType.
package chuniconst

import "fmt"

// Game codes (ChuniConstants.GAME_CODE*).
const (
	GameCode    = "SDBT"
	GameCodeNew = "SDHD"
	GameCodeInt = "SDGS"
	GameCodeCn  = "SDHJ"

	ConfigName = "chuni.yaml"
)

// Versions (ChuniConstants.VER_*).
const (
	VerChunithm             = 0
	VerChunithmPlus         = 1
	VerChunithmAir          = 2
	VerChunithmAirPlus      = 3
	VerChunithmStar         = 4
	VerChunithmStarPlus     = 5
	VerChunithmAmazon       = 6
	VerChunithmAmazonPlus   = 7
	VerChunithmCrystal      = 8
	VerChunithmCrystalPlus  = 9
	VerChunithmParadise     = 10
	VerChunithmNew          = 11
	VerChunithmNewPlus      = 12
	VerChunithmSun          = 13
	VerChunithmSunPlus      = 14
	VerChunithmLuminous     = 15
	VerChunithmLuminousPlus = 16
	VerChunithmVerse        = 17
	VerChunithmXVerse       = 18
	VerChunithmXVerseX      = 19
	VerChunithmMate         = 20
	VerChunithmMatePlus     = 21
)

// VersionNames is ChuniConstants.VERSION_NAMES.
var VersionNames = []string{
	"CHUNITHM",
	"CHUNITHM PLUS",
	"CHUNITHM AIR",
	"CHUNITHM AIR PLUS",
	"CHUNITHM STAR",
	"CHUNITHM STAR  PLUS",
	"CHUNITHM AMAZON",
	"CHUNITHM AMAZON PLUS",
	"CHUNITHM CRYSTAL",
	"CHUNITHM CRYSTAL PLUS",
	"CHUNITHM PARADISE",
	"CHUNITHM NEW!!",
	"CHUNITHM NEW PLUS!!",
	"CHUNITHM SUN",
	"CHUNITHM SUN PLUS",
	"CHUNITHM LUMINOUS",
	"CHUNITHM LUMINOUS PLUS",
	"CHUNITHM VERSE",
	"CHUNITHM X-VERSE",
	"CHUNITHM X-VERSE-X",
	"CHUNITHM MATE",
	"CHUNITHM MATE PLUS",
}

// ScoreRankInterval is one (min score, rank) tuple of the SCORE_RANK_INTERVALS lists.
type ScoreRankInterval struct {
	Score int64
	Rank  string
}

// ScoreRankIntervalsOld is ChuniConstants.SCORE_RANK_INTERVALS_OLD.
var ScoreRankIntervalsOld = []ScoreRankInterval{
	{1007500, "SSS"},
	{1000000, "SS"},
	{975000, "S"},
	{950000, "AAA"},
	{925000, "AA"},
	{900000, "A"},
	{800000, "BBB"},
	{700000, "BB"},
	{600000, "B"},
	{500000, "C"},
	{0, "D"},
}

// ScoreRankIntervalsNew is ChuniConstants.SCORE_RANK_INTERVALS_NEW.
var ScoreRankIntervalsNew = []ScoreRankInterval{
	{1009000, "SSS+"},
	{1007500, "SSS"},
	{1005000, "SS+"},
	{1000000, "SS"},
	{990000, "S+"},
	{975000, "S"},
	{950000, "AAA"},
	{925000, "AA"},
	{900000, "A"},
	{800000, "BBB"},
	{700000, "BB"},
	{600000, "B"},
	{500000, "C"},
	{0, "D"},
}

// GameVerToString is ChuniConstants.game_ver_to_string. Like the Python list
// index it panics on an out-of-range version (negative indexes count from the end).
func GameVerToString(ver int64) string {
	if ver < 0 {
		ver += int64(len(VersionNames))
	}
	if ver < 0 || ver >= int64(len(VersionNames)) {
		panic(fmt.Sprintf("list index out of range: %d", ver))
	}
	return VersionNames[ver]
}

// MapAreaConditionType enum members.
const (
	MapAreaConditionTypeInvalid                    = 0
	MapAreaConditionTypeMapCleared                 = 1
	MapAreaConditionTypeMapAreaCleared             = 2
	MapAreaConditionTypeTrophyObtained             = 3
	MapAreaConditionTypeTrophyEquipped             = 4
	MapAreaConditionTypeNameplateObtained          = 5
	MapAreaConditionTypeNameplateEquipped          = 6
	MapAreaConditionTypeCharacterObtained          = 7
	MapAreaConditionTypeCharacterEquipped          = 8
	MapAreaConditionTypeCharacterTransformEquipped = 9
	MapAreaConditionTypeMusicObtained              = 10
	MapAreaConditionTypeAvatarAccessoryObtained    = 11
	MapAreaConditionTypeAvatarAccessoryEquipped    = 12
	MapAreaConditionTypeMapIconObtained            = 13
	MapAreaConditionTypeMapIconEquipped            = 14
	MapAreaConditionTypeSystemVoiceObtained        = 15
	MapAreaConditionTypeSystemVoiceEquipped        = 16
	MapAreaConditionTypeAllJusticeCritical         = 17
	MapAreaConditionTypeRankSssp                   = 18
	MapAreaConditionTypeRankSss                    = 19
	MapAreaConditionTypeRankSsp                    = 20
	MapAreaConditionTypeRankSs                     = 21
	MapAreaConditionTypeRankSp                     = 22
	MapAreaConditionTypeRankS                      = 23
	MapAreaConditionTypeRankAaa                    = 24
	MapAreaConditionTypeRankAa                     = 25
	MapAreaConditionTypeRankA                      = 26
	MapAreaConditionTypeMinimumBest30Average       = 27
	MapAreaConditionTypeAllJustice                 = 28
	MapAreaConditionTypeFullCombo                  = 29
	MapAreaConditionTypeUnlockChallengeDiscovered  = 30
	MapAreaConditionTypeUnlockChallengeCleared     = 31
	MapAreaConditionTypeMinimumRating              = 32
)

// MapAreaConditionTypeNames maps a MapAreaConditionType value to its Python member name.
var MapAreaConditionTypeNames = map[int64]string{
	0:  "INVALID",
	1:  "MAP_CLEARED",
	2:  "MAP_AREA_CLEARED",
	3:  "TROPHY_OBTAINED",
	4:  "TROPHY_EQUIPPED",
	5:  "NAMEPLATE_OBTAINED",
	6:  "NAMEPLATE_EQUIPPED",
	7:  "CHARACTER_OBTAINED",
	8:  "CHARACTER_EQUIPPED",
	9:  "CHARACTER_TRANSFORM_EQUIPPED",
	10: "MUSIC_OBTAINED",
	11: "AVATAR_ACCESSORY_OBTAINED",
	12: "AVATAR_ACCESSORY_EQUIPPED",
	13: "MAP_ICON_OBTAINED",
	14: "MAP_ICON_EQUIPPED",
	15: "SYSTEM_VOICE_OBTAINED",
	16: "SYSTEM_VOICE_EQUIPPED",
	17: "ALL_JUSTICE_CRITICAL",
	18: "RANK_SSSP",
	19: "RANK_SSS",
	20: "RANK_SSP",
	21: "RANK_SS",
	22: "RANK_SP",
	23: "RANK_S",
	24: "RANK_AAA",
	25: "RANK_AA",
	26: "RANK_A",
	27: "MINIMUM_BEST_30_AVERAGE",
	28: "ALL_JUSTICE",
	29: "FULL_COMBO",
	30: "UNLOCK_CHALLENGE_DISCOVERED",
	31: "UNLOCK_CHALLENGE_CLEARED",
	32: "MINIMUM_RATING",
}

// LinkedVerseUnlockConditionType enum members.
const (
	LinkedVerseUnlockConditionTypePlaySongs                                 = 33
	LinkedVerseUnlockConditionTypeCourseClearAndClassEmblem                 = 34
	LinkedVerseUnlockConditionTypeTrophyObtained                            = 35
	LinkedVerseUnlockConditionTypePlaySongsInFavorite                       = 36
	LinkedVerseUnlockConditionTypeClearTeamCourseWithCharacterOfMinimumRank = 37
	LinkedVerseUnlockConditionTypeAvatarAccessoryEquipped                   = 40
	LinkedVerseUnlockConditionTypePlaySongsInOnlineBattle                   = 41
	LinkedVerseUnlockConditionTypeMapCleared                                = 42
	LinkedVerseUnlockConditionTypePlaySongsInRecommendedFolder              = 43
	LinkedVerseUnlockConditionTypeUnlockedSongs                             = 44
	LinkedVerseUnlockConditionTypeLinkedGateClearedSpecial                  = 45
)

// LinkedVerseUnlockConditionTypeNames maps a LinkedVerseUnlockConditionType value to its Python member name.
var LinkedVerseUnlockConditionTypeNames = map[int64]string{
	33: "PLAY_SONGS",
	34: "COURSE_CLEAR_AND_CLASS_EMBLEM",
	35: "TROPHY_OBTAINED",
	36: "PLAY_SONGS_IN_FAVORITE",
	37: "CLEAR_TEAM_COURSE_WITH_CHARACTER_OF_MINIMUM_RANK",
	40: "AVATAR_ACCESSORY_EQUIPPED",
	41: "PLAY_SONGS_IN_ONLINE_BATTLE",
	42: "MAP_CLEARED",
	43: "PLAY_SONGS_IN_RECOMMENDED_FOLDER",
	44: "UNLOCKED_SONGS",
	45: "LINKED_GATE_CLEARED_SPECIAL",
}

// MapAreaConditionLogicalOperator enum members.
const (
	MapAreaConditionLogicalOperatorAnd = 1
	MapAreaConditionLogicalOperatorOr  = 2
)

// MapAreaConditionLogicalOperatorNames maps a MapAreaConditionLogicalOperator value to its Python member name.
var MapAreaConditionLogicalOperatorNames = map[int64]string{
	1: "AND",
	2: "OR",
}

// AvatarCategory enum members.
const (
	AvatarCategoryWear  = 1
	AvatarCategoryHead  = 2
	AvatarCategoryFace  = 3
	AvatarCategorySkin  = 4
	AvatarCategoryItem  = 5
	AvatarCategoryFront = 6
	AvatarCategoryBack  = 7
)

// AvatarCategoryNames maps a AvatarCategory value to its Python member name.
var AvatarCategoryNames = map[int64]string{
	1: "WEAR",
	2: "HEAD",
	3: "FACE",
	4: "SKIN",
	5: "ITEM",
	6: "FRONT",
	7: "BACK",
}

// ItemKind enum members.
const (
	ItemKindNameplate       = 1
	ItemKindFrame           = 2
	ItemKindTrophy          = 3
	ItemKindSkill           = 4
	ItemKindTicket          = 5
	ItemKindPresent         = 6
	ItemKindMusicUnlock     = 7
	ItemKindMapIcon         = 8
	ItemKindSystemVoice     = 9
	ItemKindSymbolChat      = 10
	ItemKindAvatarAccessory = 11
	ItemKindUltimaUnlock    = 12
)

// ItemKindNames maps a ItemKind value to its Python member name.
var ItemKindNames = map[int64]string{
	1:  "NAMEPLATE",
	2:  "FRAME",
	3:  "TROPHY",
	4:  "SKILL",
	5:  "TICKET",
	6:  "PRESENT",
	7:  "MUSIC_UNLOCK",
	8:  "MAP_ICON",
	9:  "SYSTEM_VOICE",
	10: "SYMBOL_CHAT",
	11: "AVATAR_ACCESSORY",
	12: "ULTIMA_UNLOCK",
}

// FavoriteItemKind enum members.
const (
	FavoriteItemKindMusic     = 1
	FavoriteItemKindRival     = 2
	FavoriteItemKindCharacter = 3
)

// FavoriteItemKindNames maps a FavoriteItemKind value to its Python member name.
var FavoriteItemKindNames = map[int64]string{
	1: "MUSIC",
	2: "RIVAL",
	3: "CHARACTER",
}

// IdlistType enum members.
const (
	IdlistTypeNglist          = 1
	IdlistTypeSpecialTickets  = 3
	IdlistTypeSpecialPresents = 4
)

// IdlistTypeNames maps a IdlistType value to its Python member name.
var IdlistTypeNames = map[int64]string{
	1: "NGLIST",
	3: "SPECIAL_TICKETS",
	4: "SPECIAL_PRESENTS",
}

// EventType enum members.
const (
	EventTypeAnnouncement          = 1
	EventTypeMapFlag               = 2
	EventTypeSongUnlock            = 3
	EventTypeAttractMovie          = 4
	EventTypeRecommendedSongs      = 5
	EventTypeOnlineFlag            = 6
	EventTypeCourseRelease         = 7
	EventTypeQuestFlag             = 8
	EventTypeDuelFlag              = 9
	EventTypeAvatarAccessoryUpdate = 10
	EventTypeCopyrightDisplay      = 11
	EventTypePlayRewardFlag        = 12
	EventTypeDailyBonus            = 13
	EventTypeMissionFlag           = 14
	EventTypeUnlockChallengeFlag   = 16
)

// EventTypeNames maps a EventType value to its Python member name.
var EventTypeNames = map[int64]string{
	1:  "ANNOUNCEMENT",
	2:  "MAP_FLAG",
	3:  "SONG_UNLOCK",
	4:  "ATTRACT_MOVIE",
	5:  "RECOMMENDED_SONGS",
	6:  "ONLINE_FLAG",
	7:  "COURSE_RELEASE",
	8:  "QUEST_FLAG",
	9:  "DUEL_FLAG",
	10: "AVATAR_ACCESSORY_UPDATE",
	11: "COPYRIGHT_DISPLAY",
	12: "PLAY_REWARD_FLAG",
	13: "DAILY_BONUS",
	14: "MISSION_FLAG",
	16: "UNLOCK_CHALLENGE_FLAG",
}
