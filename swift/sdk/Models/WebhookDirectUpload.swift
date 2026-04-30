import Foundation

public struct WebhookDirectUpload: Codable {
    public let id: String
    public let timeout: Int32
    public let status: WebhookDirectUpload_Status
    public let newAssetSettings: WebhookDirectUpload_NewAssetSettings?
    public let assetId: String?
    public let corsOrigin: String
    public let url: String?
    public let test: Bool?

    public init(
        id: String,
        timeout: Int32,
        status: WebhookDirectUpload_Status,
        newAssetSettings: WebhookDirectUpload_NewAssetSettings? = nil,
        assetId: String? = nil,
        corsOrigin: String,
        url: String? = nil,
        test: Bool? = nil
    ) {
        self.id = id
        self.timeout = timeout
        self.status = status
        self.newAssetSettings = newAssetSettings
        self.assetId = assetId
        self.corsOrigin = corsOrigin
        self.url = url
        self.test = test
    }

    enum CodingKeys: String, CodingKey {
        case id
        case timeout
        case status
        case newAssetSettings = "new_asset_settings"
        case assetId = "asset_id"
        case corsOrigin = "cors_origin"
        case url
        case test
    }
}
