import Foundation

public struct DirectiveSubject: Codable {
    public let type: DirectiveSubject_Type

    public init(
        type: DirectiveSubject_Type
    ) {
        self.type = type
    }
}
