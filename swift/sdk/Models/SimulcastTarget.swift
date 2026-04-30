import Foundation

public struct SimulcastTarget: Codable {
    public let id: String
    public let passthrough: String?
    public let status: SimulcastTarget_Status
    public let streamKey: String?
    public let url: String
    public let errorSeverity: SimulcastTarget_ErrorSeverity?

    public init(
        id: String,
        passthrough: String? = nil,
        status: SimulcastTarget_Status,
        streamKey: String? = nil,
        url: String,
        errorSeverity: SimulcastTarget_ErrorSeverity? = nil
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
