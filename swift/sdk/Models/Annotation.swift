import Foundation

public struct Annotation: Codable {
    public let id: UUID
    public let note: String
    public let date: Date
    public let subPropertyId: String?

    public init(
        id: UUID,
        note: String,
        date: Date,
        subPropertyId: String? = nil
    ) {
        self.id = id
        self.note = note
        self.date = date
        self.subPropertyId = subPropertyId
    }

    enum CodingKeys: String, CodingKey {
        case id
        case note
        case date
        case subPropertyId = "sub_property_id"
    }
}
