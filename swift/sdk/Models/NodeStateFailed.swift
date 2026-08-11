import Foundation

public struct NodeStateFailed: Codable {
    public let referenceId: String
    public let status: NodeStateFailed_Status
    public let reason: String

    public init(
        referenceId: String,
        status: NodeStateFailed_Status,
        reason: String
    ) {
        self.referenceId = referenceId
        self.status = status
        self.reason = reason
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case status
        case reason
    }
}
