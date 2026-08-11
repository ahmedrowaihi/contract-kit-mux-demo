import Foundation

public struct DirectiveRunResponse: Codable {
    public let data: DirectiveRun

    public init(
        data: DirectiveRun
    ) {
        self.data = data
    }
}
