import Foundation

public struct DirectiveResponse: Codable {
    public let data: Directive

    public init(
        data: Directive
    ) {
        self.data = data
    }
}
