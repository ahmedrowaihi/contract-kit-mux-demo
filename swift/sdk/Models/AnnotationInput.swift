import Foundation

public struct AnnotationInput: Codable {
    public let note: String
    public let date: Int64
    public let subPropertyId: String?

    public init(
        note: String,
        date: Int64,
        subPropertyId: String? = nil
    ) {
        self.note = note
        self.date = date
        self.subPropertyId = subPropertyId
    }

    enum CodingKeys: String, CodingKey {
        case note
        case date
        case subPropertyId = "sub_property_id"
    }
}
