import Foundation

public struct WebhookLiveStream_SimulcastTargets: Codable {
    public let id: String
    public let passthrough: String?
    public let status: WebhookLiveStream_SimulcastTargets_Status
    public let streamKey: String?
    public let url: String
    public let errorSeverity: WebhookLiveStream_SimulcastTargets_ErrorSeverity?

    public init(
        id: String,
        passthrough: String? = nil,
        status: WebhookLiveStream_SimulcastTargets_Status,
        streamKey: String? = nil,
        url: String,
        errorSeverity: WebhookLiveStream_SimulcastTargets_ErrorSeverity? = nil
    ) {
        self.id = id
        self.passthrough = passthrough
        self.status = status
        self.streamKey = streamKey
        self.url = url
        self.errorSeverity = errorSeverity
    }

    enum CodingKeys: String, CodingKey {
        case id
        case passthrough
        case status
        case streamKey = "stream_key"
        case url
        case errorSeverity = "error_severity"
    }
}
