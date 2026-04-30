import Foundation

public struct CreateUploadRequest: Codable {
    public let timeout: Int32?
    public let corsOrigin: String
    public let newAssetSettings: AssetOptions?
    public let test: Bool?

    public init(
        timeout: Int32? = nil,
        corsOrigin: String,
        newAssetSettings: AssetOptions? = nil,
        test: Bool? = nil
    ) {
        self.timeout = timeout
        self.corsOrigin = corsOrigin
        self.newAssetSettings = newAssetSettings
        self.test = test
    }

    enum CodingKeys: String, CodingKey {
        case timeout
        case corsOrigin = "cors_origin"
        case newAssetSettings = "new_asset_settings"
        case test
    }
}
