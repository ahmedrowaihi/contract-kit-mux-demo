import Foundation

public protocol TranslateCaptionsAPI {
    /// POST /robots/v0/jobs/translate-captions
    func createTranslateCaptionsJob(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions
    ) async throws -> TranslateCaptionsJobResponse

    /// POST /robots/v0/jobs/translate-captions
    func createTranslateCaptionsJobWithResponse(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions
    ) async throws -> (TranslateCaptionsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/translate-captions/{JOB_ID}
    func getTranslateCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> TranslateCaptionsJobResponse

    /// GET /robots/v0/jobs/translate-captions/{JOB_ID}
    func getTranslateCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (TranslateCaptionsJobResponse, HTTPURLResponse)
}
