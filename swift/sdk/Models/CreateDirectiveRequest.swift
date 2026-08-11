import Foundation

public struct CreateDirectiveRequest: Codable {
    public let name: String
    public let subject: DirectiveSubject
    public let resources: [Any]?
    public let workflows: [WorkflowBinding]

    public init(
        name: String,
        subject: DirectiveSubject,
        resources: [Any]? = nil,
        workflows: [WorkflowBinding]
    ) {
        self.name = name
        self.subject = subject
        self.resources = resources
        self.workflows = workflows
    }
}
