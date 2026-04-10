package constants

const (
	MONPLAYER_PROVIDER_DEEP_LINK = "monplayer://monplayer.org?link=%s&type=provider"
	FALLBACK_LOGO_URL            = "https://cdn-icons-png.flaticon.com/512/1165/1165187.png"
	USER_AGENT                   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36"
	ACCEPT                       = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
	ACCEPT_LANGUAGE              = "vi-VN,vi;q=0.9,en-US;q=0.8,en;q=0.7"
)

const (
	LUONGSON_API_URL          = "https://api-ls.cdnokvip.com/api/get-livestream-group"
	LUONGSON_MATCH_URL        = "https://api-ls.cdnokvip.com/api/match-detail?matchId=%s"
	BUNCHAR_API_URL           = "https://apigw.bunchatv2.com/sport/matches"
	BUNCHAR_REFERER           = "https://bunchatv3.com/"
	GAVANG_API_URL            = "https://api-gavang.gvtv1.com/matches/graph"
	GAVANG_API_STREAM_DATA    = "https://api-gavang.gvtv1.com/match/%s/live"
	GAVANG_MATCH_CHAT_URL     = "https://chat.gvtv3.com/?root_page=gavang&match_id=%s"
	GAVANG_ROOM_CHAT_URL      = "https://chat.gvtv3.com/?root_page=gavang"
	GAVANG_REFERER            = "https://xem1.gv03.live/truc-tiep/"
	HOADAO_BASE_URL           = "https://hoadaotv.info/"
	HOADAO_REFERER            = "https://hoadaotv.info/%s?mode=%s"
	HOIQUAN_API_URL           = "https://sv.hoiquantv.xyz/api/v1/external/fixtures/unfinished"
	HOIQUAN_REFERER           = "https://sv2.hoiquan.live/"
	HOIQUAN_ROOM_CHAT_URL     = "https://www5.cbox.ws/box/?boxid=957822&boxtag=bST1X5"
	KHANDAIA_API_URL          = "https://api-khandai.gvtv1.com/matches/graph"
	KHANDAIA_API_STREAM_DATA  = "https://api-khandai.gvtv1.com/match/%s/live"
	KHANDAIA_MATCH_CHAT_URL   = "https://chat-khandai.gvtv3.com/?match_id=%s"
	KHANDAIA_ROOM_CHAT_URL    = "https://chat-khandai.gvtv3.com/"
	KHANDAIA_REFERER          = "https://khandaia.to/truc-tiep/%s"
	QUECHOA_BASE_URL          = "https://quechoa8.live/"
	QUECHOA_MATCH_URL         = "https://quechoa8.live/truc-tiep/%s"
	QUECHOA_REFERER           = "https://quechoa8.live/"
	SOCOLIVE_API_URL          = "https://json.vnres.co/matches.json?v=%d"
	SOCOLIVE_MATCH_URL        = "https://json.vnres.co/room/%s/detail.json?v=%d"
	STREAMED_API_URL          = "https://streamed.pk/api/sports"
	STREAMED_MATCH_URL        = "https://streamed.pk/api/matches/%s"
	STREAMED_STREAM_URL       = "https://streamed.pk/api/stream/%s/%s"
	STREAME_LIVE_MATCHES_URL  = "https://streamed.pk/api/matches/live"
	STREAM_IMAGE_FALLBACK_URL = "https://streamed.pk/api/images/poster/fallback.webp"
	THIENDINH_API_URL         = "https://sv.thiendinhtv.xyz/api/v1/external/fixtures/unfinished"
	XAYCON_API_URL            = "https://sv.xaycontv.xyz/api/v1/external/fixtures/unfinished"
	XAYCON_REFERER            = "https://sv2.xaycon1.live/"
	XAYCON_ROOM_CHAT_URL      = "https://www5.cbox.ws/box/?boxid=957822&boxtag=bST1X5"
)

const (
	// Configure provider streamed
	STREAMED_PARAM     = "/streamed"
	STREAMED_ID        = "streamed_pvd"
	STREAMED_NAME      = "Streamed"
	STREAMED_COLOR     = "#000000"
	STREAMED_IMAGE_URL = "/assets/streamed_logo.png"
	STREAMED_DESC      = "Streamed - Watch Any Live Sport Online, Best Source to watch NBA, NHL, MLB, UFC For Free!"

	// Configure provider luongson
	LUONGSON_PARAM     = "/luongson"
	LUONGSON_ID        = "luongson_pvd"
	LUONGSON_NAME      = "Lương Sơn TV"
	LUONGSON_COLOR     = "#0c1976"
	LUONGSON_IMAGE_URL = "/assets/luongson_logo.png"
	LUONGSON_DESC      = "Lương Sơn TV - Trực Tiếp Bóng Đá Miễn Phí"

	// Configure provider buncha
	BUNCHA_PARAM     = "/buncha"
	BUNCHA_ID        = "buncha_pvd"
	BUNCHA_NAME      = "Bún Chả TV"
	BUNCHA_COLOR     = "#1cb57a"
	BUNCHA_IMAGE_URL = "/assets/buncha_logo.png"
	BUNCHA_DESC      = "Bún Chả TV - Trang web phát sóng bóng đá trực tuyến miễn phí hàng đầu tại Việt Nam, mang đến trải nghiệm chất lượng cao với bình luận tiếng Việt sống động."

	// Configure provider khandaia
	KHANDAI_PARAM     = "/khandaia"
	KHANDAI_ID        = "khandaia_pvd"
	KHANDAI_NAME      = "Khán Đài A"
	KHANDAI_COLOR     = "#37b5e8"
	KHANDAI_IMAGE_URL = "/assets/khandaia_logo.png"
	KHANDAI_DESC      = "Khán Đài A - Xem Trực Tiếp Bóng Đá Khandaia Miễn Phí Nhanh Nhất"

	// Configure provider gavang
	GAVANG_PARAM     = "/gavang"
	GAVANG_ID        = "gavang_pvd"
	GAVANG_NAME      = "Gà Vàng TV"
	GAVANG_COLOR     = "#FBB03C"
	GAVANG_IMAGE_URL = "/assets/gavang_logo.png"
	GAVANG_DESC      = "GavangTV: Xem Trực Tiếp Bóng Đá GavangTV Miễn Phí Nhanh Nhất"

	// Configure provider hoiquan
	HOIQUAN_PARAM     = "/hoiquan"
	HOIQUAN_ID        = "hoiquan_pvd"
	HOIQUAN_NAME      = "Hội Quán TV"
	HOIQUAN_COLOR     = "#2563EB"
	HOIQUAN_IMAGE_URL = "/assets/hoiquan_logo.png"
	HOIQUAN_DESC      = "HoiQuanTV Thể thao trực tiếp, xem thể thao online link HoiQuan TV nhanh nhất"

	// Configure provider socolive
	SOCOLIVE_PARAM     = "/socolive"
	SOCOLIVE_ID        = "socolive_pvd"
	SOCOLIVE_NAME      = "Socolive"
	SOCOLIVE_COLOR     = "#F2BF17"
	SOCOLIVE_IMAGE_URL = "/assets/socolive_logo.png"
	SOCOLIVE_DESC      = "Socolive - Xem Trực Tiếp Bóng Đá Socolive TV Mới Nhất"

	// Configure provider hoadao
	HOADAO_PARAM     = "/hoadao"
	HOADAO_ID        = "hoadao_pvd"
	HOADAO_NAME      = "Hoa Đào TV"
	HOADAO_COLOR     = "#FB4570"
	HOADAO_IMAGE_URL = "/assets/hoadao_logo.png"
	HOADAO_DESC      = "Hoa Đào TV (hoadao.tv) là kênh xem bóng đá trực tiếp miễn phí với chất lượng Full HD, tốc độ nhanh, không giật lag. Cập nhật link xem bóng đá hôm nay và tất cả giải đấu lớn nhỏ."

	// Configure provider thiendinh
	THIENDINH_PARAM     = "/thiendinh"
	THIENDINH_ID        = "thiendinh_pvd"
	THIENDINH_NAME      = "Thiên Đình TV"
	THIENDINH_COLOR     = "#588203"
	THIENDINH_IMAGE_URL = "/assets/thiendinh_logo.png"
	THIENDINH_DESC      = "ThienDinhTV - Xem trực tiếp bóng đá, bóng chuyền, bóng rổ, billiards online nhanh nhất!"

	// Configure provider quechoa
	QUECHOA_PARAM     = "/quechoa"
	QUECHOA_ID        = "quechoa_pvd"
	QUECHOA_NAME      = "Quê Choa TV"
	QUECHOA_COLOR     = "#038218"
	QUECHOA_IMAGE_URL = "/assets/quechoa_logo.png"
	QUECHOA_DESC      = "QuechoaTV - Xem Bóng Đá Trực Tiếp HD Miễn Phí 24/7"

	// Configure provider xaycon
	XAYCON_PARAM     = "/xaycon"
	XAYCON_ID        = "xaycon_pvd"
	XAYCON_NAME      = "XayConTV"
	XAYCON_COLOR     = "#eab308"
	XAYCON_IMAGE_URL = "/assets/xaycon_logo.png"
	XAYCON_DESC      = "XayConTV - Xem trực tiếp bóng đá, bóng chuyền, bóng rổ, billiards online nhanh nhất!"
)
