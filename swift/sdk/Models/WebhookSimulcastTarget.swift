import Foundation

public struct WebhookSimulcastTarget: Codable {
    public let id: String
    public let passthrough: String?
    public let status: WebhookSimulcastTarget_Status
    public let streamKey: String?
    public let url: String
    public let errorSeverity: WebhookSimulcastTarget_ErrorSeverity?
    public let liveStreamId: String?

    public init(
        id: String,
        passthrough: String? = nil,
        status: WebhookSimulcastTarget_Status,
        streamKey: String? = nil,
        url: String,
        errorSeverity: WebhookSimulcastTarget_ErrorSeverity? = nil,
        liveStreamId: String? = nil
    ) {
        self.id = id
        self.passthrough = passthrough
        self.status = status
        self.streamKey = streamKey
        self.url = url
        self.errorSeverity = errorSeverity
        self.liveStreamId = liveStreamId
    }

    enum CodingKeys: String, CodingKey {
        case id
        case passthrough
        case status
        case streamKey = "stream_key"
        case url
        case errorSeverity = "error_severity"
        case liveStreamId = "live_stream_id"
    }
}
