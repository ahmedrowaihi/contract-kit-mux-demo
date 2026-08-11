import Foundation

public struct AssetShots: Codable {
    public let status: AssetShots_Status
    public let shotsManifestUrl: String?
    public let errors: AssetShots_Errors?

    public init(
        status: AssetShots_Status,
        shotsManifestUrl: String? = nil,
        errors: AssetShots_Errors? = nil
    ) {
        self.status = status
        self.shotsManifestUrl = shotsManifestUrl
        self.errors = errors
    }

    enum CodingKeys: String, CodingKey {
        case status
        case shotsManifestUrl = "shots_manifest_url"
        case errors
    }
}
