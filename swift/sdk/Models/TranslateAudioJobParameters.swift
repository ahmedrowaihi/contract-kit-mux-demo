import Foundation

public struct TranslateAudioJobParameters: Codable {
    public let assetId: String
    public let toLanguageCode: String
    public let uploadToMux: Bool?

    public init(
        assetId: String,
        toLanguageCode: String,
        uploadToMux: Bool? = nil
    ) {
        self.assetId = assetId
        self.toLanguageCode = toLanguageCode
        self.uploadToMux = uploadToMux
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case toLanguageCode = "to_language_code"
        case uploadToMux = "upload_to_mux"
    }
}
