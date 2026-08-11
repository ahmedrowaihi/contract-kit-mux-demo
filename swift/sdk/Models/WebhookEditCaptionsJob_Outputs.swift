import Foundation

public struct WebhookEditCaptionsJob_Outputs: Codable {
    public let totalReplacementCount: Int
    public let uploadedTrackId: String?
    public let temporaryVttUrl: String?

    public init(
        totalReplacementCount: Int,
        uploadedTrackId: String? = nil,
        temporaryVttUrl: String? = nil
    ) {
        self.totalReplacementCount = totalReplacementCount
        self.uploadedTrackId = uploadedTrackId
        self.temporaryVttUrl = temporaryVttUrl
    }

    enum CodingKeys: String, CodingKey {
        case totalReplacementCount = "total_replacement_count"
        case uploadedTrackId = "uploaded_track_id"
        case temporaryVttUrl = "temporary_vtt_url"
    }
}
