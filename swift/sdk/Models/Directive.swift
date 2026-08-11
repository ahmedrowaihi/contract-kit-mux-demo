import Foundation

public struct Directive: Codable {
    public let id: String
    public let name: String
    public let subject: DirectiveSubject
    public let resources: [Any]
    public let workflows: [WorkflowBinding]
    public let createdAt: Int
    public let updatedAt: Int

    public init(
        id: String,
        name: String,
        subject: DirectiveSubject,
        resources: [Any],
        workflows: [WorkflowBinding],
        createdAt: Int,
        updatedAt: Int
    ) {
        self.id = id
        self.name = name
        self.subject = subject
        self.resources = resources
        self.workflows = workflows
        self.createdAt = createdAt
        self.updatedAt = updatedAt
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case subject
        case resources
        case workflows
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
}
