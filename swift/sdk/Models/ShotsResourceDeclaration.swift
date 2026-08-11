import Foundation

public struct ShotsResourceDeclaration: Codable {
    public let referenceId: String
    public let type: ShotsResourceDeclaration_Type
    public let source: Source?

    public init(
        referenceId: String,
        type: ShotsResourceDeclaration_Type,
        source: Source? = nil
    ) {
        self.referenceId = referenceId
        self.type = type
        self.source = source
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case type
        case source
    }
}
