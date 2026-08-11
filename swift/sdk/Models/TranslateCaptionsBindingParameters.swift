import Foundation

public struct TranslateCaptionsBindingParameters: Codable {
    public let toLanguageCode: String
    public let uploadToMux: Bool?

    public init(
        toLanguageCode: String,
        uploadToMux: Bool? = nil
    ) {
        self.toLanguageCode = toLanguageCode
        self.uploadToMux = uploadToMux
    }

    enum CodingKeys: String, CodingKey {
        case toLanguageCode = "to_language_code"
        case uploadToMux = "upload_to_mux"
    }
}
