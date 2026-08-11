import Foundation

public struct GeneratePremiumCaptionsBindingParameters: Codable {
    public let languageCode: String?
    public let replaceExisting: Bool?
    public let trackName: String?
    public let includeSpeakers: Bool?
    public let includeWords: Bool?
    public let uploadToMux: Bool?
    public let phrases: GeneratePremiumCaptionsPhrases?

    public init(
        languageCode: String? = nil,
        replaceExisting: Bool? = nil,
        trackName: String? = nil,
        includeSpeakers: Bool? = nil,
        includeWords: Bool? = nil,
        uploadToMux: Bool? = nil,
        phrases: GeneratePremiumCaptionsPhrases? = nil
    ) {
        self.languageCode = languageCode
        self.replaceExisting = replaceExisting
        self.trackName = trackName
        self.includeSpeakers = includeSpeakers
        self.includeWords = includeWords
        self.uploadToMux = uploadToMux
        self.phrases = phrases
    }

    enum CodingKeys: String, CodingKey {
        case languageCode = "language_code"
        case replaceExisting = "replace_existing"
        case trackName = "track_name"
        case includeSpeakers = "include_speakers"
        case includeWords = "include_words"
        case uploadToMux = "upload_to_mux"
        case phrases
    }
}
