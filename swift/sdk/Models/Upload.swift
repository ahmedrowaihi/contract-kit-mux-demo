import Foundation

public struct Upload: Codable {
    public let id: String
    public let timeout: Int32
    public let status: Upload_Status
    public let newAssetSettings: AssetOptions?
    public let assetId: String?
    public let error: Upload_Error?
    public let corsOrigin: String
    public let url: String?
    public let test: Bool?

    public init(
        id: String,
        timeout: Int32,
        status: Upload_Status,
        newAssetSettings: AssetOptions? = nil,
        assetId: String? = nil,
        error: Upload_Error? = nil,
        corsOrigin: String,
        url: String? = nil,
        test: Bool? = nil
    ) {
        self.id = id
        self.timeout = timeout
        self.status = status
        self.newAssetSettings = newAssetSettings
        self.assetId = assetId
        self.error = error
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
        case error
        case corsOrigin = "cors_origin"
        case url
        case test
    }
}
