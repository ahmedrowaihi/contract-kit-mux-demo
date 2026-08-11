import Foundation

public struct WebhookEditCaptionsJob_Parameters_Replacements: Codable {
    public let find: String
    public let replace: String
    public let caseSensitive: Bool?

    public init(
        find: String,
        replace: String,
        caseSensitive: Bool? = nil
    ) {
        self.find = find
        self.replace = replace
        self.caseSensitive = caseSensitive
    }

    enum CodingKeys: String, CodingKey {
        case find
        case replace
        case caseSensitive = "case_sensitive"
    }
}
