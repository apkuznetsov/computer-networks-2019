using System.IO;
using System.Net;

namespace Lab3
{
    class FtpClient
    {
        readonly static int maxDeep = 3;

        readonly string host;
        readonly string username;
        readonly string password;
        Directory rootDirectory;

        public FtpClient(string host_, string username_, string password_)
        {
            host = host_;
            username = username_;
            password = password_;
            rootDirectory = new Directory(host_, true);
        }

        public Directory GetDirectoryStructure()
        {
            Start(host, username, password, rootDirectory, 1);
            return rootDirectory;
        }

        private void Start(string host, string username_, string password_, Directory rootDirectory_, int deep_)
        {
            if (deep_ > maxDeep)
                return;

            FtpWebRequest ftpWebRequest = (FtpWebRequest)WebRequest.Create("ftp://" + host);

            /* ListDirectoryDetails: 
             * команда LIST, 
             * возвращает подробный список файлов на FTP-сервере: */
            ftpWebRequest.Method = WebRequestMethods.Ftp.ListDirectoryDetails;
            ftpWebRequest.Credentials = new NetworkCredential(username_, password_);

            // при переопределении во вложенном классе возвращает ответ на интернет-запрос:
            FtpWebResponse ftpWebResponse = (FtpWebResponse)ftpWebRequest.GetResponse();

            /* реализует TextReader, 
             * который считывает символы из потока байтов в определённой кодировке: */
            StreamReader streamReader = new StreamReader(ftpWebResponse.GetResponseStream());

            /* получает значение, 
             * определяющее находится ли позиция текущего потока в конце потока: */
            if (!streamReader.EndOfStream)
            {
                /* cчитывает все символы, начиная с текущей позиции до конца потока —
                   подробный LIST-ответ, пример в комментарии к FtpListParser.Parse. */
                string stringResponse = streamReader.ReadToEnd();

                /* разбор строк LIST вынесен в Lab3.FtpListParser (тот же код,
                   что видит браузерная мастерская): пропуск ссылок на каталоги,
                   классификация «-»/«d» и извлечение имён, в том числе с пробелами. */
                foreach (FtpListParser.Entry entry in FtpListParser.Parse(stringResponse))
                {
                    if (!entry.IsDirectory) // если файл
                    {
                        rootDirectory_.AddSubdirectory(new Directory(entry.Name, false));
                    }
                    else // если папка
                    {
                        Directory subdirectory = new Directory(entry.Name, true);

                        // рекурсия:
                        Start(host + "/" + entry.Name, username_, password, subdirectory, deep_++);

                        rootDirectory_.AddSubdirectory(subdirectory);
                    }
                }
            }
        }
    }
}
