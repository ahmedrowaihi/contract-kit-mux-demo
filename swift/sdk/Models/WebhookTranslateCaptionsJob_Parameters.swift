import Foundation

public struct WebhookTranslateCaptionsJob_Parameters: Codable {
    public let assetId: String
    public let trackId: String
    public let toLanguageCode: String
    public let uploadToMux: Bool?

    public init(
        assetId: String,
        trackId: String,
        toLanguageCode: String,
        uploadToMux: Bool? = nil
    ) {
        self.assetId = assetId
        self.trackId = trackId
        self.toLanguageCode = toLanguageCode
        self.uploadToMux = uploadToMux
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case trackId = "track_id"
        case toLanguageCode = "to_language_code"
        case uploadToMux = "upload_to_mux"
    }
}
