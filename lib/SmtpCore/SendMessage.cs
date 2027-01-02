using System;
using System.Net;
using System.Net.Mail;
using System.Net.Mime;

namespace Lab4
{
    public static class SendMessage
    {
        #region mail
        // Construction half only — no network. Shared by the WinForms sender and
        // the browser workshop (which renders the resulting MailMessage onto wire).
        public static MailMessage Build(
            string from_,
            string to_,
            string subject_,
            string body_,
            string attachment_)
        {
            MailMessage mailMessage = new MailMessage();
            mailMessage.From = new MailAddress(from_);  // From: адрес отправителя. Представляет объект MailAddress.

            to_.Replace(" ", "");
            string[] toArr = to_.Split(',');
            foreach (string recipient in toArr)
                mailMessage.To.Add(recipient);      // To: адрес получателя. Также представляет объект MailAddress.

            mailMessage.Subject = subject_;  // Subject: определяет тему письма.
            mailMessage.Body = body_;    // Body: непосредственно текст письма.

            if (attachment_ != "")
            {
                // Конструктор сам определяет содержимое по файлу; тип — generic
                // application/octet-stream вместо прежнего «всегда PDF».
                Attachment attachment = new Attachment(attachment_);
                mailMessage.Attachments.Add(attachment);
            }

            return mailMessage;
        }

        // Same in-memory half of Build for callers without a filesystem
        // (the browser workshop attaches picked files; System.Net.Mail
        // gives the same generic application/octet-stream as by path).
        public static void AddMemoryAttachment(MailMessage mailMessage, System.IO.Stream content, string fileName)
        {
            mailMessage.Attachments.Add(new Attachment(content, fileName));
        }
        #endregion

        #region client
        /* Для отправки почты в среде интернет используется протокол SMTP 
         * (Simple Mail Transfer Protocol). 
         * Данный протокол указывает, 
         * как почтовые сервера взаимодействуют при передаче электронной почты.
         * 
         * Host:        SMTP-сервер, с которого производится отправление почты.
         * Port:        порт, используемый SMP-сервером.
         * Credentials: аутентификационные данные отправителя. */
        public static string UserNameFrom(string from_) => from_.Substring(0, from_.IndexOf(@"@"));

        public static void Configure(SmtpClient smtpClient, string host_, int port_,
            string from_, string password_)
        {
            smtpClient.Host = host_;
            smtpClient.Port = port_;

            smtpClient.Credentials = new NetworkCredential(UserNameFrom(from_), password_);

            /* EnableSsl: указывает,
             * будет ли использоваться протокол SSL при отправке. */
            smtpClient.EnableSsl = true;

            smtpClient.DeliveryMethod = SmtpDeliveryMethod.Network; // Электронная почта отправляется по сети на сервер SMTP.
        }
        #endregion

        #region sending
        public static void Send(
            string from_,
            string to_,
            string subject_,
            string body_,
            string attachment_,
            string host_,
            int port_,
            string password_)
        {
            MailMessage mailMessage = Build(from_, to_, subject_, body_, attachment_);

            SmtpClient smtpClient = new SmtpClient();
            Configure(smtpClient, host_, port_, from_, password_);

            smtpClient.Send(mailMessage);

            smtpClient.Dispose();
            mailMessage.Dispose();
        }
        #endregion
    }
}
