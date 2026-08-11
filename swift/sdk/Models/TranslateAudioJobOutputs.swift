import Foundation

public struct TranslateAudioJobOutputs: Codable {
    public let uploadedTrackId: String?
    public let temporaryAudioUrl: String?

    public init(
        uploadedTrackId: String? = nil,
        temporaryAudioUrl: String? = nil
    ) {
        self.uploadedTrackId = uploadedTrackId
        self.temporaryAudioUrl = temporaryAudioUrl
    }

    enum CodingKeys: String, CodingKey {
        case uploadedTrackId = "uploaded_track_id"
        case temporaryAudioUrl = "temporary_audio_url"
    }
}
