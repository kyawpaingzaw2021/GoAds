package bot

// ═══════════════════════════════════════════════════════════
// Callback data prefixes — single source of truth for parsing
// ═══════════════════════════════════════════════════════════

// Sessions
const (
	cbSessionsAllPage = "sessions_all_p_"
	cbSessionsMyPage  = "sessions_my_p_"
	cbSessViewPrefix  = "sess_view_"
	cbSessDelConfirm  = "sess_del_confirm_"
	cbSessDelDo       = "sess_del_do_"
	cbSessOwnerPrefix = "sess_owner_"
	cbSessUserPrefix  = "sessions_u_"
)

// Users
const (
	cbUsersPagePrefix = "users_page_"
	cbUserInfoPrefix  = "user_info_"
	cbUserDelDoPrefix = "user_del_do_"
	cbUserDelPrefix   = "user_del_"
	cbPromotePrefix   = "promote_"
	cbDemotePrefix    = "demote_"
)

// Quota
const (
	cbQuotaEditPrefix   = "quota_edit_"
	cbQuotaSetPrefix    = "quota_set_"
	cbQuotaCustomPrefix = "quota_custom_"
)

// Stats
const (
	cbStatsChannelsPrefix = "stats_channels_"
	cbStatsAdsJoinPrefix  = "stats_adsjoin_"
)

// Channels
const (
	cbChDelDoPrefix = "ch_del_do_"
	cbChDelPrefix   = "ch_del_"
)

// Config
const (
	cbViewPctPrefix     = "view_pct_"
	cbReactPctPrefix    = "react_pct_"
	cbAdsClickPrefix    = "ads_click_"
	cbSharePctPrefix    = "share_pct_"
	cbPostCountPrefix   = "pc_"
	cbConcurrencyPrefix = "cc_"
)

// Accounts (data menu)
const (
	cbAccPagePrefix       = "acc_p_"
	cbAccViewPrefix       = "acc_view_"
	cbAccDelDoPrefix      = "acc_del_do_"
	cbAccDelConfirmPrefix = "acc_del_confirm_"
	cbAccTransferDoPrefix = "acc_transfer_do_"
	cbAccTransferPrefix   = "acc_transfer_"
)
