import Foundation

public struct AnnotationResponse: Codable {
    public let data: Annotation

    public init(
        data: Annotation
    ) {
        self.data = data
    }
}
