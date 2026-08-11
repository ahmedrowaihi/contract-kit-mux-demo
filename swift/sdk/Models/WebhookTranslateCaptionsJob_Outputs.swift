import Foundation

public struct WebhookTranslateCaptionsJob_Outputs: Codable {
    public let uploadedTrackId: String?
    public let temporaryVttUrl: String?

    public init(
        uploadedTrackId: String? = nil,
        temporaryVttUrl: String? = nil
    ) {
        self.uploadedTrackId = uploadedTrackId
        self.temporaryVttUrl = temporaryVttUrl
    }

    enum CodingKeys: String, CodingKey {
        case uploadedTrackId = "uploaded_track_id"
        case temporaryVttUrl = "temporary_vtt_url"
    }
}
