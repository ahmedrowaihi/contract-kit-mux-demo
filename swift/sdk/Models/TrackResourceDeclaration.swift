import Foundation

public struct TrackResourceDeclaration: Codable {
    public let referenceId: String
    public let type: TrackResourceDeclaration_Type
    public let kind: TrackResourceDeclaration_Kind
    public let language: String?
    public let source: Source?

    public init(
        referenceId: String,
        type: TrackResourceDeclaration_Type,
        kind: TrackResourceDeclaration_Kind,
        language: String? = nil,
        source: Source? = nil
    ) {
        self.referenceId = referenceId
        self.type = type
        self.kind = kind
        self.language = language
        self.source = source
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case type
        case kind
        case language
        case source
    }
}
