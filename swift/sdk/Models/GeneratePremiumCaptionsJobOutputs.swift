import Foundation

public struct GeneratePremiumCaptionsJobOutputs: Codable {
    public let trackId: String?
    public let languageCode: String
    public let temporarySrtUrl: String?
    public let temporaryWordsUrl: String?
    public let replacedTrackId: String?

    public init(
        trackId: String? = nil,
        languageCode: String,
        temporarySrtUrl: String? = nil,
        temporaryWordsUrl: String? = nil,
        replacedTrackId: String? = nil
    ) {
        self.trackId = trackId
        self.languageCode = languageCode
        self.temporarySrtUrl = temporarySrtUrl
        self.temporaryWordsUrl = temporaryWordsUrl
        self.replacedTrackId = replacedTrackId
    }

    enum CodingKeys: String, CodingKey {
        case trackId = "track_id"
        case languageCode = "language_code"
        case temporarySrtUrl = "temporary_srt_url"
        case temporaryWordsUrl = "temporary_words_url"
        case replacedTrackId = "replaced_track_id"
    }
}
