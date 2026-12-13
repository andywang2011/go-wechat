package qrcode

const docBase = "https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/qrcode-link"

// DocURL returns the official documentation URL for an API path.
func DocURL(path string) string {
	switch path {
	case PathGetWxaCode:
		return docBase + "/qr-code/getQRCode.html"
	case PathGetWxaCodeUnlimit:
		return docBase + "/qr-code/getUnlimitedQRCode.html"
	case PathCreateWxaQRCode:
		return docBase + "/qr-code/getQRCode.html"
	case PathQueryScheme:
		return docBase + "/url-scheme/queryScheme.html"
	case PathGenerateScheme:
		return docBase + "/url-scheme/generateScheme.html"
	case PathGenerateNFCScheme:
		return docBase + "/url-scheme/generateNFCScheme.html"
	case PathGenerateURLLink:
		return docBase + "/url-link/generateUrlLink.html"
	case PathQueryURLLink:
		return docBase + "/url-link/queryUrlLink.html"
	case PathGenShortLink:
		return docBase + "/short-link/generateShortLink.html"
	default:
		return docBase + "/qr-code/getQRCode.html"
	}
}
