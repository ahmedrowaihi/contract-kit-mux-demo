import Foundation

public struct WebhookTranslateCaptionsJob_Outputs: Codable {
    public let trackId: String?
    public let uploadedTrackId: String?
    public let temporaryVttUrl: String?

    public init(
        trackId: String? = nil,
        uploadedTrackId: String? = nil,
        temporaryVttUrl: String? = nil
    ) {
        self.trackId = trackId
        self.uploadedTrackId = uploadedTrackId
        self.temporaryVttUrl = temporaryVttUrl
    }

    enum CodingKeys: String, CodingKey {
        case trackId = "track_id"
        case uploadedTrackId = "uploaded_track_id"
        case temporaryVttUrl = "temporary_vtt_url"
    }
}
