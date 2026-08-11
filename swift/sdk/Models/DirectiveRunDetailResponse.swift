import Foundation

public struct DirectiveRunDetailResponse: Codable {
    public let data: DirectiveRunDetail

    public init(
        data: DirectiveRunDetail
    ) {
        self.data = data
    }
}
